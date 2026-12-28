package live

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/roobir/f12/internal/model"
)

// Written by Envoy 1.40.2.
const refused = `{"health_checker_type":"HTTP","host":{"socket_address":{"protocol":"TCP","address":"192.0.2.1","port_value":80,"resolver_name":""}},"cluster_name":"pool-p","timestamp":"2026-12-27T03:40:22.859Z","health_check_failure_event":{"failure_type":"ACTIVE","first_check":true,"http_status_code":400}}` + "\n"

func TestFaultsFollowTheLog(t *testing.T) {
	path := filepath.Join(t.TempDir(), "health.log")
	f := faults{path: path}
	look := func() Fault {
		pools := map[string][]Member{"p": {{Address: "192.0.2.1:80", State: Failed, Fault: &Fault{}}}}
		f.explain(pools)
		return *pools["p"][0].Fault
	}
	write := func(text string) {
		t.Helper()
		file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		if _, err := file.WriteString(text); err != nil {
			t.Fatal(err)
		}
	}
	if got := look(); got != (Fault{}) {
		t.Errorf("without a log: %+v", got)
	}
	write("nonsense\n" + refused[:100])
	if got := look(); got != (Fault{}) {
		t.Errorf("half a line: %+v", got)
	}
	write(refused[100:])
	if got := look(); got != (Fault{FaultAnswer, 400}) {
		t.Errorf("an answer of 400: %+v", got)
	}
	write(`{"host":{"socket_address":{"address":"192.0.2.1","port_value":80}},"cluster_name":"pool-p","eject_unhealthy_event":{"failure_type":"NETWORK_TIMEOUT"}}` + "\n")
	if got := look(); got != (Fault{Kind: FaultTimeout}) {
		t.Errorf("a timeout: %+v", got)
	}
	filler := make([]byte, maxHealthLog)
	for i := range filler {
		filler[i] = '\n'
	}
	write(string(filler))
	look()
	if info, err := os.Stat(path); err != nil || info.Size() != 0 {
		t.Error("a long log must start again")
	}
	write(refused)
	if got := look(); got.Status != 400 {
		t.Errorf("after starting again: %+v", got)
	}
	write(`{"host":{"socket_address":{"address":"192.0.2.1","port_value":80}},"cluster_name":"pool-p","add_healthy_event":{"first_check":false}}` + "\n")
	if got := look(); got != (Fault{}) {
		t.Errorf("a server that is back: %+v", got)
	}
}

func TestExplain(t *testing.T) {
	for _, c := range []struct {
		fault Fault
		check model.Monitor
		want  string
	}{
		{Fault{FaultAnswer, 400}, model.Monitor{Statuses: "200-399"}, "it answered 400 instead of 200-399"},
		{Fault{FaultAnswer, 204}, model.Monitor{}, "it answered 204 instead of 200"},
		{Fault{FaultAnswer, 200}, model.Monitor{Contains: "ready"}, "it answered 200, but without the expected text"},
		{Fault{FaultAnswer, 500}, model.Monitor{Contains: "ready"}, "it answered 500 instead of 200"},
		{Fault{FaultAnswer, 0}, model.Monitor{Kind: "grpc"}, "its gRPC service does not report that it is serving"},
		{Fault{Kind: FaultConnection}, model.Monitor{}, "no connection"},
		{Fault{Kind: FaultTimeout}, model.Monitor{Timeout: 3}, "no answer within 3 s"},
		{Fault{}, model.Monitor{}, ""},
	} {
		s := Sample{Pools: map[string][]Member{"p": {{State: Failed, Fault: &c.fault}}}}
		s.Explain(func(string) (model.Monitor, bool) { return c.check, true })
		if got := s.Pools["p"][0].Problem; got != c.want {
			t.Errorf("%+v: %q, want %q", c.fault, got, c.want)
		}
	}
}

func TestMergeNamesTheHostsThatCannotReachAServer(t *testing.T) {
	good, bad := Member{Address: "192.0.2.1:80", State: Healthy}, Member{Address: "192.0.2.1:80", State: Failed, Fault: &Fault{Kind: FaultTimeout}}
	host := func(name string, m Member) Sample { return Sample{Host: name, Pools: map[string][]Member{"p": {m}}} }
	m := Merge([]Sample{host("", good), host("edge-2", bad), host("edge-1", bad)}).Pools["p"][0]
	if m.State != Failed || m.Fault == nil || len(m.FailedOn) != 2 || m.FailedOn[0] != "edge-1" {
		t.Errorf("some: %+v", m)
	}
	if m := Merge([]Sample{host("", bad), host("edge-1", bad)}).Pools["p"][0]; m.FailedOn != nil {
		t.Errorf("all of them: %v", m.FailedOn)
	}
}
