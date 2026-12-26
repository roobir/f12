package waf

// size-exception: one table of requests, which is easier to read in one place.
// Runs the real Core Rule Set in this process.

import (
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/corazawaf/coraza/v3/types"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/rulepack"
)

func rules(t testing.TB) Filter {
	dir := os.Getenv("F12_RULES")
	if dir == "" {
		t.Skip("F12_RULES is not set; scripts/fetch-rules.sh gets them")
	}
	r, err := rulepack.Open(rulepack.Ref{Version: "4.25.3"}, dir)
	if err != nil {
		t.Fatal(err)
	}
	return Filter{Rules: r}
}

// ask sends a request through the filter and returns the status it was blocked with, or 0.
func ask(t testing.TB, s model.Site, p model.WAFProfile, method, uri, contentType, body string) (int, []int) {
	t.Helper()
	w, err := Load(s, p, rules(t))
	if err != nil {
		t.Fatal(err)
	}
	tx := w.NewTransaction()
	defer tx.Close()
	tx.ProcessConnection("192.0.2.1", 1234, "127.0.0.1", 80)
	tx.ProcessURI(uri, method, "HTTP/1.1")
	tx.SetServerName("x.test")
	headers := map[string]string{"Host": "x.test", ":path": uri, "User-Agent": "test", "Accept": "*/*"}
	if contentType != "" {
		headers["Content-Type"], headers["Content-Length"] = contentType, strconv.Itoa(len(body))
	}
	for k, v := range headers {
		tx.AddRequestHeader(k, v)
	}
	it := tx.ProcessRequestHeaders()
	if it == nil {
		it, _, err = tx.WriteRequestBody([]byte(body))
		if err != nil {
			t.Fatal(err)
		}
	}
	if it == nil {
		if it, err = tx.ProcessRequestBody(); err != nil {
			t.Fatal(err)
		}
	}
	ids := []int{}
	for _, m := range tx.MatchedRules() {
		if m.Message() != "" && model.Excludable(m.Rule().ID()) {
			ids = append(ids, m.Rule().ID())
		}
	}
	return status(it), ids
}

func status(it *types.Interruption) int {
	if it == nil {
		return 0
	}
	return it.Status
}

func site(mode string, exclusions ...model.Exclusion) model.Site {
	return model.Site{ID: "s", WAF: model.SiteWAF{Mode: mode, Exclusions: exclusions}}
}

const (
	xss  = "%3Cscript%3Ealert(1)%3C/script%3E"
	sqli = "1%27%20OR%20%271%27=%271"
	form = "application/x-www-form-urlencoded"
	js   = "application/json"
)

func TestBlocksAttacksAndNothingElse(t *testing.T) {
	big := `{"text":"` + strings.Repeat("all fine ", 40_000) + `"}`
	for _, c := range []struct {
		what, method, uri, contentType, body string
		status                               int
	}{
		{"a page", "GET", "/shop?item=42&sort=price", "", "", 0},
		{"script in a parameter", "GET", "/?q=" + xss, "", "", 403},
		{"SQL in a parameter", "GET", "/?id=" + sqli, "", "", 403},
		{"SQL in a form", "POST", "/", form, "id=" + sqli, 403},
		{"script in JSON", "POST", "/", js, `{"a":{"b":"<script>alert(1)</script>"}}`, 403},
		{"script in JSON with another name", "POST", "/", "application/vnd.api+json", `{"a":"<script>alert(1)</script>"}`, 403},
		{"a path outside the site", "GET", "/?f=../../../../etc/passwd", "", "", 403},
		{"an API call", "DELETE", "/api/items/3", "", "", 0},
		{"an API change", "PATCH", "/api/items/3", "application/merge-patch+json", `{"name":"new"}`, 0},
		{"an upload", "PUT", "/files/a.bin", "application/octet-stream", "\x00\x01\x02", 0},
		{"a photo", "PUT", "/files/a.jpg", "image/jpeg", strings.Repeat("\xff\x00&=", 5000), 0},
		{"an unknown type", "POST", "/", "application/x-java-serialized-object", "x", 403},
		{"an unusual method", "TRACE", "/", "", "", 403},
		{"a file upload", "POST", "/", "multipart/form-data; boundary=b", upload("photo.jpg", "\xff\xd8\xff harmless"), 0},
		{"an upload named like a web shell", "POST", "/", "multipart/form-data; boundary=b", upload("shell.php", "<?php system($_GET[0]);"), 403},
		{"Arabic text", "POST", "/", js, `{"text":"مرحبا بكم في متجرنا، نتمنى لكم يوما سعيدا!!!! 👋👋👋👋"}`, 0},
		{"an attack behind a broken character", "GET", "/?q=%3Cscript%FF%3Ealert(1)%3C/script%3E" + strings.Repeat("+", 40), "", "", 403},
		{"broken JSON", "POST", "/", js, `{"a":`, 400},
		{"JSON behind a space that is not ASCII", "POST", "/", "\u00a0" + js, `{"a":"<script>alert(1)</script>"}`, 403},
		{"SQL with vertical tabs", "GET", "/?id=1%0bunion%0bselect%0bpassword%0bfrom%0busers", "", "", 403},
		{"SQL on a line of its own", "GET", "/?id=hello%0a" + sqli, "", "", 403},
		{"an attack after 1000 parameters", "POST", "/", form, strings.Repeat("a=1&", 1000) + "id=" + sqli, 400},
		{"a file with a name in Arabic", "POST", "/", "multipart/form-data; boundary=b", upload("صورة (1).jpg", "\xff\xd8\xff harmless"), 0},
		{"a file name inside the name of a field", "POST", "/", "multipart/form-data; boundary=b", part(`name="a; filename=shell.php; "`), 400},
		{"a file name in EBCDIC", "POST", "/", "multipart/form-data; boundary=b", part(`name="a"; filename="a.txt"; filename*=ibm037''%A2`), 400},
		{"JSON larger than what is inspected", "POST", "/", js, big, 0},
		{"an attack before that point", "POST", "/", form, "id=" + sqli + "&text=" + strings.Repeat("x", 200_000), 403},
	} {
		if status, ids := ask(t, site(model.WAFBlock), model.DefaultWAFProfile, c.method, c.uri, c.contentType, c.body); status != c.status {
			t.Errorf("%s: %d instead of %d, rules %v", c.what, status, c.status, ids)
		}
	}
}

func TestLearningNeverBlocks(t *testing.T) {
	strict := model.WAFProfile{Paranoia: 4, Threshold: 1, BodyKB: 1, RejectLarger: true}
	for _, body := range []string{"id=" + sqli, strings.Repeat("x", 5000), "%%%"} {
		if status, _ := ask(t, site(model.WAFLearn), strict, "POST", "/?q="+xss, form, body); status != 0 {
			t.Errorf("learning blocked a request with %d", status)
		}
	}
	if status, _ := ask(t, site(model.WAFBlock), strict, "POST", "/", form, strings.Repeat("x", 5000)); status != 413 {
		t.Errorf("a body over the limit: %d instead of 413", status)
	}
}

func TestNoRulesIsAnError(t *testing.T) {
	if _, err := Load(site(model.WAFBlock), model.DefaultWAFProfile, Filter{}); err == nil {
		t.Error("a filter without rules was accepted")
	}
	f := rules(t)
	f.Rules.Dir = t.TempDir()
	if _, err := Load(site(model.WAFBlock), model.DefaultWAFProfile, f); err == nil {
		t.Error("a filter whose files are missing was accepted")
	}
}

func part(header string) string {
	return "--b\r\nContent-Disposition: form-data; " + header + "\r\n\r\nx\r\n--b--\r\n"
}

func upload(name, content string) string {
	return "--b\r\nContent-Disposition: form-data; name=\"file\"; filename=\"" + name + "\"\r\nContent-Type: image/jpeg\r\n\r\n" + content + "\r\n--b--\r\n"
}
