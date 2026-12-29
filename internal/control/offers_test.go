package control

// Every group of hosts gets its own settings and nothing else.

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/certs"
	"github.com/roobir/f12/internal/compile"
	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/secrets"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/store/storetest"
	"github.com/roobir/f12/internal/xds"
)

// fleet is other hosts that accept everything.
type fleet struct {
	offers map[string][]byte
	old    []string
}

func (f *fleet) Groups(context.Context) ([]string, error) {
	return []string{"dmz", model.DefaultGroup}, nil
}
func (f *fleet) Offer(o map[string][]byte)                       { f.offers = o }
func (f *fleet) Try(context.Context, hosts.Trial) error          { return nil }
func (f *fleet) Older(context.Context, string) ([]string, error) { return f.old, nil }
func (f *fleet) Confirm(context.Context) error                   { return nil }

func TestTheEdgeLearnsNothingInternal(t *testing.T) {
	box, err := secrets.New([]byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}
	st := storetest.Open(t, t.TempDir(), box)
	keys := map[string][]byte{}
	objects := []store.Object{}
	put := func(kind, id string, v any) {
		body, _ := json.Marshal(v)
		objects = append(objects, store.Object{Kind: kind, ID: id, Body: body})
	}
	for id, group := range map[string]string{"wiki": model.DefaultGroup, "shop": "dmz"} {
		name := id + ".test"
		pair, err := certs.SelfSigned(name)
		if err != nil {
			t.Fatal(err)
		}
		keys[id] = pair.Key
		if err := st.SaveIssued(t.Context(), store.Certificate{ID: id, Names: []string{name}, Source: store.SourceImport, Status: store.CertReady, Chain: string(pair.Chain)}, pair.Key); err != nil {
			t.Fatal(err)
		}
		put("pools", "pool-of-"+id, model.Pool{ID: "pool-of-" + id, Name: name, Algorithm: "round_robin",
			Members: []model.Member{{Address: "backend-" + name, Port: 80, Weight: 1, State: model.MemberEnabled}}})
		put("sites", id, model.Site{ID: id, Name: name, Enabled: true, Kind: model.KindHTTP, Hostnames: []string{name}, PoolID: "pool-of-" + id, Groups: []string{group}})
	}
	if err := st.PutAll(t.Context(), objects); err != nil {
		t.Fatal(err)
	}
	f := &fleet{}
	c := New(st, xds.New(), f, Options{Bind: "0.0.0.0", HTTPPort: 8080, HTTPSPort: 8443})
	if err := c.Restore(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Commit(t.Context(), "test", ""); err != nil {
		t.Fatal(err)
	}
	out, pools, err := compile.Unmarshal(f.offers["dmz"])
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Clusters) != 1 || len(out.Secrets) != 1 || len(pools) != 1 || pools[0].Members[0].Address != "backend-shop.test" {
		t.Errorf("the edge got %d clusters, %d certificates and pools %+v", len(out.Clusters), len(out.Secrets), pools)
	}
	all, err := out.Marshal(pools) // decoded and encoded again, so nothing can hide
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(all, f.offers["dmz"]) {
		t.Error("settings change on their way to another host")
	}
	var raw struct{ Resources []byte }
	if err := json.Unmarshal(all, &raw); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(raw.Resources, []byte("shop.test")) || !bytes.Contains(raw.Resources, keys["shop"]) {
		t.Error("this check cannot see names or keys")
	}
	if bytes.Contains(raw.Resources, []byte("wiki")) || bytes.Contains(raw.Resources, keys["wiki"]) || strings.Contains(string(all), "wiki") {
		t.Error("the edge learns about internal sites")
	}
}

func TestSchemasNeedNewHosts(t *testing.T) {
	c := &Controller{fleet: &fleet{old: []string{"edge"}}}
	cfg := &model.Config{Sites: []model.Site{{ID: "s", Name: "shop", Enabled: true, WAF: model.SiteWAF{Mode: model.WAFBlock, EndpointsID: "l"}}},
		Endpoints: []model.EndpointList{{ID: "l", Schemas: map[string]json.RawMessage{"a": json.RawMessage(`{}`)}, Endpoints: []model.Endpoint{{Path: "/", Body: &model.Body{Schema: "a"}}}}}}
	if err := c.checkSchemas(t.Context(), cfg); err == nil || !strings.Contains(err.Error(), "update edge first") {
		t.Errorf("%v", err)
	}
	cfg.Endpoints[0].Endpoints[0].Body = nil
	if err := c.checkSchemas(t.Context(), cfg); err != nil {
		t.Errorf("without schemas: %v", err)
	}
}
