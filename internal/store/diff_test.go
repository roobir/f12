package store

// Which fields a change names.

import (
	"slices"
	"testing"

	"github.com/roobir/f12/internal/model"
)

func TestDiffNamesTheFields(t *testing.T) {
	was := model.Site{ID: "s", Name: "s", Hostnames: []string{"a.test"}, ScriptIDs: []string{"x"}}
	now := was
	now.Hostnames, now.ScriptIDs, now.TLSID = []string{"b.test"}, nil, "t"
	got, err := Diff(&model.Config{Sites: []model.Site{was}}, &model.Config{Sites: []model.Site{now}})
	if err != nil || len(got) != 1 || !slices.Equal(got[0].Fields, []string{"hostnames", "scriptIds", "tlsId"}) {
		t.Errorf("%v %+v", err, got)
	}
}
