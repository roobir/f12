package feed

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestTheListIsReadAgainWhenItIsTooOld(t *testing.T) {
	asked := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked++
		w.Write([]byte(`[{"tag_name":"v1.0.0"},{"tag_name":"v2.0.0","draft":true}]`))
	}))
	defer s.Close()
	f := New(s.URL)
	for _, step := range []struct {
		age, maxAge time.Duration
		want        int
	}{{0, Asked, 1}, {0, Asked, 1}, {2 * time.Minute, Hourly, 1}, {2 * time.Minute, Asked, 2}, {2 * time.Hour, Hourly, 3}} {
		f.read = f.read.Add(-step.age)
		list, err := f.Releases(t.Context(), step.maxAge)
		if err != nil || len(list) != 1 || asked != step.want {
			t.Errorf("%+v: %v %v, asked %d times", step, list, err, asked)
		}
	}
}
