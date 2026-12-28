package live

// Why a server fails its health check. Envoy only tells that in a log, which it writes when a server
// fails for the first time, is taken out, or comes back.

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"net/netip"
	"os"
	"strings"

	"github.com/roobir/f12/internal/compile"
)

// maxHealthLog is when the log starts again. A server that comes and goes all day would fill the memory.
const maxHealthLog = 1 << 20

// Kinds of faults. Without one, Envoy has not said yet why.
const (
	FaultAnswer     = "answer"     // it answered, but not as expected
	FaultConnection = "connection" // no connection, or it broke
	FaultTimeout    = "timeout"
)

// Fault is what the last failed health check found.
type Fault struct {
	Kind   string `json:"kind,omitempty"`
	Status int    `json:"status,omitempty"` // of an HTTP answer
}

type healthEvent struct {
	Host struct {
		Socket struct {
			Address string `json:"address"`
			Port    uint16 `json:"port_value"`
		} `json:"socket_address"`
	} `json:"host"`
	Cluster string        `json:"cluster_name"`
	First   *healthFailed `json:"health_check_failure_event"`
	Out     *healthFailed `json:"eject_unhealthy_event"`
	Back    *struct{}     `json:"add_healthy_event"`
}

type healthFailed struct {
	Type   string `json:"failure_type"`
	Status int    `json:"http_status_code"`
}

var faultKinds = map[string]string{"ACTIVE": FaultAnswer, "NETWORK": FaultConnection, "NETWORK_TIMEOUT": FaultTimeout}

// faults follows the log. The key is the pool and the address of the server.
type faults struct {
	path  string
	read  int64
	known map[string]Fault
}

func faultKey(pool, address string) string { return pool + " " + address }

// follow reads what is new. The log only explains, so a problem with it is no reason to fail.
func (f *faults) follow() {
	file, err := os.OpenFile(f.path, os.O_RDWR, 0)
	if err != nil {
		return // no pool has a check
	}
	defer file.Close()
	if info, err := file.Stat(); err != nil {
		return
	} else if info.Size() < f.read {
		f.read, f.known = 0, nil
	}
	if _, err := file.Seek(f.read, io.SeekStart); err != nil {
		return
	}
	lines := bufio.NewReader(file)
	var complete bool
	for {
		line, err := lines.ReadBytes('\n')
		if err != nil {
			complete = errors.Is(err, io.EOF) && len(line) == 0 // otherwise Envoy is still writing the last one
			break
		}
		f.read += int64(len(line))
		f.note(line)
	}
	if complete && f.read > maxHealthLog && file.Truncate(0) == nil { // Envoy appends, so it goes on at the start
		f.read = 0
	}
}

func (f *faults) note(line []byte) {
	var e healthEvent
	pool, ours := "", false
	if json.Unmarshal(line, &e) == nil {
		pool, ours = strings.CutPrefix(e.Cluster, compile.PoolPrefix)
	}
	ip, err := netip.ParseAddr(e.Host.Socket.Address)
	if !ours || err != nil {
		return
	}
	key := faultKey(pool, netip.AddrPortFrom(ip, e.Host.Socket.Port).String())
	failed := e.Out
	if failed == nil {
		failed = e.First
	}
	if failed != nil {
		if f.known == nil {
			f.known = map[string]Fault{}
		}
		f.known[key] = Fault{Kind: faultKinds[failed.Type], Status: failed.Status}
	} else if e.Back != nil {
		delete(f.known, key)
	}
}

// explain adds the reasons to the servers that fail their check.
func (f *faults) explain(pools map[string][]Member) {
	f.follow()
	for id, members := range pools {
		for i, m := range members {
			if m.Fault != nil {
				why := f.known[faultKey(id, m.Address)]
				members[i].Fault = &why
			}
		}
	}
}
