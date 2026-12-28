package live

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"strconv"
	"strings"

	"github.com/roobir/f12/internal/compile"
)

// host is the part of Envoy's cluster report that F12 shows.
type host struct {
	Hostname string `json:"hostname"`
	Address  struct {
		Socket struct {
			Address string `json:"address"`
			Port    uint16 `json:"port_value"`
		} `json:"socket_address"`
	} `json:"address"`
	Health struct {
		EDS     string `json:"eds_health_status"`
		Active  bool   `json:"failed_active_health_check"`
		Outlier bool   `json:"failed_outlier_check"`
	} `json:"health_status"`
	Stats []struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	} `json:"stats"`
}

func parsePools(raw []byte) (map[string][]Member, error) {
	var doc struct {
		Clusters []struct {
			Name  string `json:"name"`
			Hosts []host `json:"host_statuses"`
		} `json:"cluster_statuses"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("read Envoy clusters: %w", err)
	}
	out := map[string][]Member{}
	for _, c := range doc.Clusters {
		id, ok := strings.CutPrefix(c.Name, compile.PoolPrefix)
		if !ok {
			continue
		}
		out[id] = []Member{}
		for _, h := range c.Hosts {
			m, err := h.member()
			if err != nil {
				return nil, err
			}
			out[id] = append(out[id], m)
		}
	}
	return out, nil
}

func (h host) member() (Member, error) {
	ip, err := netip.ParseAddr(h.Address.Socket.Address)
	if err != nil {
		return Member{}, err
	}
	m := Member{Host: h.Hostname, Address: netip.AddrPortFrom(ip, h.Address.Socket.Port).String(), State: Healthy}
	if h.Health.Active {
		m.Fault = &Fault{}
	}
	switch {
	case h.Health.EDS == "DRAINING":
		m.State = Draining
	case h.Health.EDS == "UNHEALTHY":
		m.State = Offline
	case h.Health.Active || h.Health.Outlier:
		m.State = Failed
	}
	for _, s := range h.Stats {
		if s.Name == "rq_active" {
			m.Active, _ = strconv.Atoi(s.Value) // absent and zero mean the same
		}
	}
	return m, nil
}
