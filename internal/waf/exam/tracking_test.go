package exam

import (
	"testing"

	"github.com/roobir/f12/internal/model"
)

func TestTrackingParameters(t *testing.T) {
	for _, tracking := range []bool{true, false} {
		list := shop()
		list.Tracking = tracking
		f := rules(t)
		f.Config, f.Schemas = &model.Config{Endpoints: []model.EndpointList{list}}, t.TempDir()
		s := model.Site{ID: "s", Name: "s", Enabled: true, Kind: model.KindHTTP, WAF: model.SiteWAF{Mode: model.WAFBlock, EndpointsID: "shop", Endpoints: model.PatchBlock}}
		cases := []Case{get("/?utm_source=news&utm_medium=mail&fbclid=IwAR0x&gclid=a-b_c&trk=public_post"), get("/search?q=hello&trkInfo=a&igsh=b&igshid=c"),
			get("/?utm_source=%3Cscript%3Ealert(1)%3C/script%3E"), get("/?utm_=1"), get("/?xfbclid=1"), get("/?fbclid2=1"), get("/?a=1&utm_source=b")}
		got, err := ask(t.Context(), s, model.DefaultWAFProfile, f, "x.test", cases)
		if err != nil {
			t.Fatal(err)
		}
		for i, c := range cases {
			if want := !tracking || i > 1; got[i].stopped != want {
				t.Errorf("tracking %v: %s: stopped %v, rules %v", tracking, c.Path, got[i].stopped, got[i].rules)
			}
		}
	}
}
