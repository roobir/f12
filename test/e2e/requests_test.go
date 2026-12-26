package e2e

// Requests of visitors on their way from a real Envoy to the syslog export.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"google.golang.org/grpc"

	"github.com/roobir/f12/internal/access"
	"github.com/roobir/f12/internal/xds"
)

// serve makes the services that an Envoy uses.
func (r *rig) serve(ctx context.Context) (*xds.Server, *grpc.Server) {
	x, g := xds.New(), grpc.NewServer()
	x.Register(ctx, g)
	r.requests.Register(g)
	return x, g
}

func TestRequestsAreReported(t *testing.T) {
	r := start(t)
	app := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer app.Close()
	r.put("pools", "p", pool("p", member(t, app)))
	r.put("sites", "s", site("s", "x.test", "p"))
	r.commit()
	keep := func(context.Context) error { return nil }
	if err := r.ctl.UseRequests(t.Context(), true, keep); err != nil {
		t.Fatal(err)
	}
	var got []access.Request
	r.eventually("a request to be reported", func() bool {
		r.get(r.url("x.test", "/shop?token=hidden"))
		more, _ := r.requests.Take(100)
		got = append(got, more...)
		return len(got) > 0
	})
	first := got[0]
	if first.Path != "/shop" || first.Host != "x.test" || first.Method != "GET" || first.Status != 200 || first.Client != "127.0.0.1" || first.Request == "" || first.At == 0 {
		t.Errorf("%+v", first)
	}
	if err := r.ctl.UseRequests(t.Context(), false, keep); err != nil {
		t.Fatal(err)
	}
	r.eventually("the reports to end", func() bool {
		r.requests.Take(1000)
		r.get(r.url("x.test", "/after"))
		time.Sleep(1500 * time.Millisecond) // Envoy sends once a second
		late, _ := r.requests.Take(1000)
		return len(late) == 0
	})
}
