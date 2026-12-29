package e2e

// The test of a filter runs in F12 itself. The real Envoy has to come to the same answers.

import (
	"context"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/waf/exam"
)

var oneExam sync.Mutex // F12 refuses a second one, and these tests run side by side

func TestExamAgreesWithEnvoy(t *testing.T) {
	for _, app := range []string{"", model.AppDAV, model.AppGit} {
		t.Run("app "+app, func(t *testing.T) { agree(t, app) })
	}
}

func agree(t *testing.T, app string) {
	const refused = http.StatusForbidden
	w := model.SiteWAF{Mode: model.WAFBlock, App: app, Exclusions: []model.Exclusion{{RuleID: 941100, PathKind: "prefix", Path: "/search"}}}
	r, events := protected(t, hello, w)
	s := site("s", "x.test", "p")
	s.WAF = w
	in, err := r.rules.Installation(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	oneExam.Lock()
	result, err := exam.Run(t.Context(), s, model.DefaultWAFProfile, in.Filters(&model.Config{})[0], exam.Options{Brief: true})
	oneExam.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	if len(events()) > 0 {
		t.Errorf("the test counts as %d attacks", len(events()))
	}
	client := r.client()
	for _, a := range result.Answers {
		req, err := http.NewRequestWithContext(context.Background(), a.Method, r.url("x.test", "/"), strings.NewReader(a.Body))
		if err != nil {
			t.Fatal(err)
		}
		req.URL.Opaque = "//x.test:" + strconv.Itoa(r.https) + a.Path // as written, without tidying up
		for k, v := range a.AllHeaders("x.test") {
			if k != "Host" && k != "Content-Length" {
				req.Header.Set(k, v)
			}
		}
		res, err := client.Do(req)
		if err != nil {
			t.Errorf("%s: %v", a.ID, err)
			continue
		}
		_, _ = io.Copy(io.Discard, res.Body)
		res.Body.Close()
		if stopped := res.StatusCode == refused || res.StatusCode == http.StatusBadRequest; stopped != a.Stopped {
			t.Errorf("%s (%s): the test says stopped %v, Envoy answered %d", a.ID, a.About, a.Stopped, res.StatusCode)
		}
	}
}
