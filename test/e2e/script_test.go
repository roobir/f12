package e2e

import (
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/engine"
	"github.com/roobir/f12/internal/live"
	"github.com/roobir/f12/internal/model"
	lua "github.com/roobir/f12/plugins/script"
)

func scriptRig(t *testing.T, scripts ...model.Script) *rig {
	r := start(t)
	app := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		w.Header().Set("Server-Secret", "v1")
		w.Header().Set("Seen", q.Header.Get("X-Added"))
		w.Write([]byte("app"))
	}))
	t.Cleanup(app.Close)
	r.put("pools", "p", pool("p", member(t, app)))
	s := site("s", "a.test", "p")
	for _, x := range scripts {
		x.Name = x.ID
		r.put("scripts", x.ID, x)
		s.ScriptIDs = append(s.ScriptIDs, x.ID)
	}
	r.put("sites", "s", s)
	r.put("sites", "other", site("other", "b.test", "p"))
	r.commit()
	return r
}

func TestScriptsChangeOnlyTheirSite(t *testing.T) {
	r := scriptRig(t, model.Script{ID: "one", Source: `
function envoy_on_request(h)
  if h:headers():get(":path") == "/closed" then h:respond({[":status"] = "403"}, "closed") end
  h:headers():add("x-added", "one")
end
function envoy_on_response(h) h:headers():remove("server-secret") end`},
		model.Script{ID: "two", Source: `function envoy_on_request(h) h:headers():replace("x-added", h:headers():get("x-added") .. "-two") end`})
	if res, body := r.get(r.url("a.test", "/")); body != "app" || res.Header.Get("Seen") != "one-two" || res.Header.Get("Server-Secret") != "" {
		t.Errorf("%s %v", body, res.Header)
	}
	if res, body := r.get(r.url("a.test", "/closed")); res.StatusCode != 403 || body != "closed" {
		t.Errorf("%d %s", res.StatusCode, body)
	}
	if res, _ := r.get(r.url("b.test", "/closed")); res.StatusCode != 200 || res.Header.Get("Seen") != "" || res.Header.Get("Server-Secret") == "" {
		t.Errorf("the other site changed: %d %v", res.StatusCode, res.Header)
	}
}

// Every line tries to leave the sandbox. The app sees which of them got something.
func TestScriptsStayInTheirSandbox(t *testing.T) {
	var out strings.Builder
	for _, name := range []string{"io", "debug", "package", "require", "ffi", "jit", "loadstring", "load", "dofile", "getfenv", "setfenv",
		"getmetatable", "rawset", "pcall", "xpcall", "coroutine", "_G", "os.execute", "os.getenv", "os.remove", "string.dump", "(\"\").dump",
		"h.httpCall", "h.clearRouteCache", "h.setUpstreamOverrideHost"} {
		out.WriteString("if " + name + " then found = found .. ' " + strings.ReplaceAll(name, `"`, "") + "' end\n")
	}
	r := scriptRig(t, model.Script{ID: "x", Source: "function envoy_on_request(h)\nlocal found = 'none'\n" + out.String() + "h:headers():add('x-added', found)\nend"})
	if res, _ := r.get(r.url("a.test", "/")); res.Header.Get("Seen") != "none" {
		t.Errorf("reachable: %s", res.Header.Get("Seen"))
	}
}

func TestScriptsThatFail(t *testing.T) {
	for name, line := range map[string]string{"loop": "while true do end", "error": "nothing.here = 1", "memory": "('x'):rep(1e9)"} {
		t.Run(name, func(t *testing.T) {
			source := "function envoy_on_request(h)\n" + line + "\nend"
			r := scriptRig(t, model.Script{ID: "x", Source: source})
			if res, body := r.get(r.url("a.test", "/")); res.StatusCode != 200 || body != "app" {
				t.Errorf("the request did not go on: %d %s", res.StatusCode, body)
			}
			if n := live.NewSampler(r.engine.AdminSocket()).Sample(t.Context()).ScriptErrors; n != 1 {
				t.Errorf("%d failures counted", n)
			}
			r.put("scripts", "x", model.Script{ID: "x", Name: "x", Source: source, Refuse: true})
			r.commit()
			if res, body := r.get(r.url("a.test", "/")); res.StatusCode != 500 || body != "" {
				t.Errorf("the request was not refused: %d %s", res.StatusCode, body)
			}
		})
	}
}

func TestTryingAScript(t *testing.T) {
	envoy := os.Getenv("F12_ENVOY")
	if envoy == "" {
		t.Skip("F12_ENVOY is not set")
	}
	request, response := []lua.Header{{Name: ":path", Value: "/a"}, {Name: "X-Old", Value: "1"}}, []lua.Header{{Name: "server", Value: "é\"\\"}}
	path := lua.Header{Name: ":path", Value: "/a"}
	for name, c := range map[string]struct {
		source string
		want   lua.Result
	}{
		"syntax":                {"x = 1\nfunction envoy_on_request(h\nx end", lua.Result{Problem: "My script:3: ')' expected near 'x'"}},
		"compiled":              {"\x1bLJ\x02", lua.Result{Problem: "the script has characters that are not text"}},
		"compiled after a line": {"# x\n\x1bLJ\x02", lua.Result{Problem: "the script has characters that are not text"}},
		"endless":               {"while true do end", lua.Result{Problem: "stopped, because it ran for too long"}},
		"changes": {`function envoy_on_request(h) h:headers():remove("x-old") h:headers():replace("x-new", h:headers():get(":path")) h:logInfo("hi") end
			function envoy_on_response(h) local all = "" for k, v in pairs(h:headers()) do all = all .. k .. v end h:headers():replace("x-copy", all) end`,
			lua.Result{Request: []lua.Header{path, {Name: "x-new", Value: "/a"}}, Logs: []lua.Header{{Name: "info", Value: "hi"}},
				Response: []lua.Header{response[0], {Name: "x-copy", Value: "serveré\"\\"}}}},
		"answers": {`function envoy_on_request(h) h:respond({[":status"] = "403"}, "no") end`, lua.Result{Answer: []lua.Header{{Name: ":status", Value: "403"}}, Body: "no",
			Request: []lua.Header{path, {Name: "x-old", Value: "1"}}}},
		"loops": {"function envoy_on_request(h) for k in pairs(h:headers()) do h:headers():remove(k) end end", lua.Result{
			Problem: "My script:1: headers cannot change while a loop goes through them", Request: []lua.Header{path, {Name: "x-old", Value: "1"}}, Response: response}},
		"fails": {"function envoy_on_request(h)\nh:nothing()\nend", lua.Result{Problem: "My script:2: attempt to call method 'nothing' (a nil value)",
			Request: []lua.Header{path, {Name: "x-old", Value: "1"}}, Response: response}},
	} {
		message, err := engine.TryLua(t.Context(), envoy, t.TempDir(), lua.Try(lua.Source{Name: "My script", Text: c.source}, request, response))
		if got := lua.Read(message); err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %v\n got %+v\nwant %+v", name, err, got, c.want)
		}
	}
}
