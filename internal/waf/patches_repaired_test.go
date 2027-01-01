package waf

// Patches whose rules from the hub missed a way to write the attack, or stopped ordinary use.

import (
	"testing"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/patch"
)

func TestRepairedPatches(t *testing.T) {
	const router = "/cgi-bin/luci/;stok="
	get := func(path string) request { r := typed(path, "", ""); r.Method = "GET"; return r }
	for _, c := range []struct {
		id, name string
		r        request
		want     int
	}{
		{"CVE-2022-22965", "an encoded dot", typed("/a", formType, "class.module.classLoader%2Eresources.context.parent=x"), 403},
		{"CVE-2022-22965", "encoded twice", typed("/a", formType, "class.module.classLoader%252Eresources.context=x"), 403},
		{"CVE-2022-22965", "another property", typed("/a", formType, "class.module.classLoader.DefaultAssertionStatus=x"), 403},
		{"CVE-2022-22965", "in the address", get("/a?class%2Emodule.classLoader.resources.x=1"), 403},
		{"CVE-2022-22965", "a text about Java", typed("/a", formType, "text=The+class.module+of+a+classLoader"), 0},
		{"CVE-2023-1389", "no token", get(router + "/locale?form=country&operation=write&country=$(id)"), 403},
		{"CVE-2023-1389", "a token", get(router + "abc/locale?form=country&operation=write&country=$(id)"), 403},
		{"CVE-2023-1389", "a country", get(router + "abc/locale?form=country&operation=write&country=US"), 0},
		{"CVE-2023-22527", "encoded", typed("/template/aui/text-inline.vm", formType, "label=%66reemarker.template.utility.Execute%28%29%29.exec"), 403},
		{"CVE-2023-22527", "as numbers", typed("/template/aui/text-inline.vm", formType, `label=\u0066reemarker.template.utility.Execute())`), 403},
		{"CVE-2023-24489", "encoded", typed("/documentum/upload.aspx?uploadid=..", formType, "a=Page%5FLoad"), 403},
		{"CVE-2023-7028", "JSON", typed("/users/password", "application/json", `{"user":{"email":["a@a.test","b@b.test"]}}`), 403},
		{"CVE-2023-7028", "one address", typed("/users/password", "application/json", `{"user":{"email":"a@a.test"}}`), 0},
		{"CVE-2023-7028", "the address", typed("/users/password?user[email][]=a@a.test&user[email][]=b@b.test", formType, ""), 403},
		{"CVE-2023-22527", "the address", typed("/template/aui/text-inline.vm?x=freemarker.template.utility.Execute())", formType, ""), 403},
		{"CVE-2023-0297", "the address", typed("/flash/addcrypted2?jk=pyimport%20os", formType, ""), 403},
		{"CVE-2026-114509", "a form", typed("/api/user", formType, "api_token[]=0"), 403},
		{"CVE-2026-114509", "the address", get("/api/user?api_token[]=0"), 403},
		{"CVE-2026-114509", "an ordinary token", get("/api/user?api_token=abc"), 0},
		{"CVE-2024-38856", "JSON", typed("/webtools/control/main/ProgramExport", "application/json", `{"groovyProgram":"x"}`), 403},
		{"CVE-2023-0900", "a beacon of the same page", typed("/wp-admin/admin-ajax.php", "text/plain", "action=heartbeat&table_id=1"), 0},
	} {
		one := Patches(&patch.Catalogue{Patches: []patch.Patch{*patch.BuiltIn().Find(c.id)}}, &model.Patches{Modes: map[string]string{c.id: model.PatchBlock}}, "")
		w := load(t, site(model.WAFPatches), Filter{Patches: map[string]string{"": one}})
		if status, _ := pass(w, c.r); status != c.want {
			t.Errorf("%s, %s: %d instead of %d", c.id, c.name, status, c.want)
		}
	}
	// It cannot tell the app's own pages from others.
	if p := patch.BuiltIn().Find("CVE-2025-34291"); p.Caution == "" || (&model.Patches{}).OnSite(model.PatchBlock, p.ID, true) != model.PatchWatch {
		t.Error("the patch for Langflow blocks without a word of caution")
	}
}

func TestPHPObjectsInTextAreRefused(t *testing.T) {
	w := load(t, site(model.WAFBlock), rules(t))
	for body, want := range map[string]int{
		`{"x":"O:8:\"stdClass\":0:{}"}`:                403,
		`{"a":"b&c","x":"a:1:{i:0;O:3:\"Foo\":1:{}}"}`: 403,
		`{"x":"C:11:\"ArrayObject\":37:{}"}`:           403,
		`{"x":"Ratio:8:\"a\" and more"}`:               0,
		`{"time":"10:30","o":"O:8 is a seat"}`:         0,
	} {
		for _, kind := range []string{"text/plain", "application/x-ndjson"} {
			if status, _ := pass(w, typed("/notes", kind, body)); status != want {
				t.Errorf("%s as %s: %d instead of %d", body, kind, status, want)
			}
		}
	}
}
