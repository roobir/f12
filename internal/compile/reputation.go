package compile

// Turning away addresses on the block list. Envoy reads the list from a file and marks requests from
// those addresses; every site then decides what that means.

import (
	"path/filepath"
	"slices"

	corev3 "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	policyv3 "github.com/envoyproxy/go-control-plane/envoy/config/rbac/v3"
	routev3 "github.com/envoyproxy/go-control-plane/envoy/config/route/v3"
	taggingv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/ip_tagging/v3"
	rbacv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/rbac/v3"
	hcmv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/network/http_connection_manager/v3"
	"google.golang.org/protobuf/types/known/anypb"

	"github.com/roobir/f12/internal/access"
	"github.com/roobir/f12/internal/model"
)

const (
	listedHeader = "x-f12-listed" // sanitize and the filter itself remove what visitors send
	listedStats  = access.NotePrefix
)

// reputationFilters exist only while CrowdSec is on. An older host does not have the file, and would
// otherwise refuse settings that do not even need it.
func (c *compiler) reputationFilters() []*hcmv3.HttpFilter {
	if !c.Config.Settings.CrowdSec.On() {
		return nil
	}
	list := &corev3.DataSource{Specifier: &corev3.DataSource_Filename{Filename: c.Blocklist},
		WatchedDirectory: &corev3.WatchedDirectory{Path: filepath.Dir(c.Blocklist)}}
	return []*hcmv3.HttpFilter{
		c.httpFilter("f12.list", &taggingv3.IPTagging{IpTagsDatasource: list, IpTagHeader: &taggingv3.IPTagging_IpTagHeader{Header: listedHeader}}),
		c.httpFilter(filterListed, &rbacv3.RBAC{RulesStatPrefix: listedStats, ShadowRulesStatPrefix: listedStats}),
	}
}

// listedFilter refuses marked requests, or only counts them. The policy has the name of the site,
// because Envoy counts by policy.
func (c *compiler) listedFilter(s model.Site) *anypb.Any {
	settings := c.Config.Settings
	marked := &policyv3.Principal{Identifier: &policyv3.Principal_Header{Header: &routev3.HeaderMatcher{Name: listedHeader,
		HeaderMatchSpecifier: &routev3.HeaderMatcher_PresentMatch{PresentMatch: true}}}}
	who := []*policyv3.Principal{marked}
	if welcome := remote(slices.Concat(settings.CrowdSec.NeverBlock, settings.TrustedProxies)); len(welcome) > 0 {
		who = append(who, &policyv3.Principal{Identifier: &policyv3.Principal_NotId{NotId: &policyv3.Principal{
			Identifier: &policyv3.Principal_OrIds{OrIds: &policyv3.Principal_Set{Ids: welcome}}}}})
	}
	rules := &policyv3.RBAC{Action: policyv3.RBAC_DENY, Policies: map[string]*policyv3.Policy{s.ID: {
		Permissions: []*policyv3.Permission{{Rule: &policyv3.Permission_Any{Any: true}}},
		Principals:  []*policyv3.Principal{{Identifier: &policyv3.Principal_AndIds{AndIds: &policyv3.Principal_Set{Ids: who}}}}}}}
	out := &rbacv3.RBAC{TrackPerRuleStats: true}
	if settings.CrowdSec.Mode == model.CrowdSecBlock {
		out.Rules = rules
	} else {
		out.ShadowRules = rules
	}
	return c.pack(&rbacv3.RBACPerRoute{Rbac: out})
}
