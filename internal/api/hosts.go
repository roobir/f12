package api

// The other hosts: how they are doing, letting new ones join and removing them.

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/release"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/watch"
)

func (s *Server) hostRoutes(mux *http.ServeMux) {
	s.read(mux, "GET /api/v1/hosts", auth.RoleReader, s.listHosts)
	s.change(mux, "POST /api/v1/hosts", auth.RoleAdmin, "created join code", s.inviteHost)
	s.change(mux, "DELETE /api/v1/hosts/{id}", auth.RoleAdmin, "removed host", func(r *http.Request) (string, any, error) {
		name, err := s.Hosts.Remove(r.Context(), r.PathValue("id"))
		return name, nil, err
	})
	s.change(mux, "POST /api/v1/hosts/update", auth.RoleAdmin, "updated hosts", s.updateHosts)
	s.change(mux, "PUT /api/v1/hosts/{id}/standby", auth.RoleOperator, "changed who is in service", s.setStandby)
}

// hostList also names those that were invited but have not joined yet.
type hostList struct {
	Hosts   []hosts.View        `json:"hosts"`
	Invited []store.JoinCode    `json:"invited"`
	Control []store.ControlHost `json:"control"` // empty with SQLite, where there is only one
}

func (s *Server) listHosts(r *http.Request) (any, error) {
	all, err := s.carriers(r)
	if err != nil {
		return nil, err
	}
	out := hostList{Hosts: all, Invited: []store.JoinCode{}}
	if out.Control, err = s.Store.ControlHosts(r.Context()); err != nil {
		return nil, err
	}
	codes, err := s.Store.JoinCodes(r.Context())
	for _, c := range codes {
		if !c.Automatic {
			out.Invited = append(out.Invited, c)
		}
	}
	return out, err
}

// carriers are all hosts that carry traffic, this one first.
func (s *Server) carriers(r *http.Request) ([]hosts.View, error) {
	others, err := s.Hosts.List(r.Context())
	if err != nil || !s.LocalEngine {
		return others, err
	}
	all := append([]hosts.View{s.thisHost(r)}, others...)
	return all, s.activeSince(r.Context(), all)
}

// activeSince looks up in the event log when a host took over the shared address.
func (s *Server) activeSince(ctx context.Context, all []hosts.View) error {
	last, err := s.Store.LastNews(ctx, watch.HostActive, watch.HostHolds)
	if errors.Is(err, store.ErrNotFound) {
		return nil
	} else if err != nil {
		return err
	}
	for i := range all {
		if h := &all[i]; h.Shared != nil && h.Shared.Here && h.ID == last.Object && last.Code == watch.HostActive {
			h.ActiveSince = last.Started
		}
	}
	return nil
}

func (s *Server) thisHost(r *http.Request) hosts.View {
	v := hosts.View{Host: store.Host{ID: hosts.Local, Group: model.DefaultGroup, Version: release.Current, Engine: release.Engine},
		Local: true, Online: true, State: hosts.Current, Standby: s.Hosts.OnStandby(hosts.Local)}
	v.EngineUp, v.Away, v.Shared = s.Machine.Report(r.Context())
	if _, v.Problem = s.Control.Active(); v.Problem != "" {
		v.State = hosts.Rejected
	}
	return v
}

// updateHosts gives hosts the version of this one. The answer comes at once; the list of hosts says how it goes.
func (s *Server) updateHosts(r *http.Request) (string, any, error) {
	var in struct{ IDs []string }
	if err := decode(r, &in); err != nil {
		return "", nil, err
	}
	if s.Launcher != nil {
		if l, err := s.Launcher.Status(r.Context()); err != nil {
			return "", nil, err
		} else if l.OnTrial {
			return "", nil, httpError{http.StatusConflict, "this version is still on trial here; wait until it has passed"}
		}
	}
	return strings.Join(in.IDs, ", ") + " to " + release.Current, nil, s.Hosts.UpdateHosts(in.IDs)
}

type joinCode struct {
	Name  string `json:"name"`
	Code  string `json:"code"`
	Until int64  `json:"until"`
}

func (s *Server) inviteHost(r *http.Request) (string, any, error) {
	var in struct{ Name, Group, Address string }
	if err := decode(r, &in); err != nil {
		return "", nil, err
	}
	code, until, err := hosts.Invite(r.Context(), s.Store, hosts.Invitation{Name: in.Name, Group: in.Group, Address: in.Address, WorksFor: hosts.CodeWorksFor})
	return in.Name + " in group " + in.Group, joinCode{in.Name, code, until.Unix()}, err
}

func (s *Server) setStandby(r *http.Request) (string, any, error) {
	var in struct{ On bool }
	if err := decode(r, &in); err != nil {
		return "", nil, err
	}
	all, err := s.carriers(r)
	if err != nil {
		return "", nil, err
	}
	name, err := s.Hosts.SetStandby(r.Context(), all, r.PathValue("id"), in.On)
	if name == "" {
		name = "this host"
	}
	if in.On {
		return name + " is out of service", nil, err
	}
	return name + " is back in service", nil, err
}
