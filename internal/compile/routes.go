package compile

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	corev3 "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	routev3 "github.com/envoyproxy/go-control-plane/envoy/config/route/v3"

	"github.com/roobir/f12/internal/model"
)

func table(name string, hosts []*routev3.VirtualHost) *routev3.RouteConfiguration {
	return &routev3.RouteConfiguration{Name: name, VirtualHosts: hosts,
		MostSpecificHeaderMutationsWins: true, ValidateClusters: boolean(false)}
}

// routes builds the table of one filter chain: its sites, a 421 for sites that live on another
// chain and a 404 for unknown names.
func (c *compiler) routes(name, scheme string, sites []model.Site, elsewhere []string) *routev3.RouteConfiguration {
	hosts := []*routev3.VirtualHost{}
	for _, s := range sites {
		hosts = append(hosts, c.virtualHost(s, scheme))
	}
	if len(elsewhere) > 0 {
		hosts = append(hosts, fixed("misdirected", elsewhere, 421, "This connection cannot serve that hostname.\n"))
	}
	return table(name, append(hosts, fixed("unknown", []string{"*"}, 404, "No site has this hostname.\n")))
}

// plainRoutes is port 80: a redirect to HTTPS unless the site allows plain HTTP.
func (c *compiler) plainRoutes(groups []group) *routev3.RouteConfiguration {
	hosts := []*routev3.VirtualHost{}
	for _, g := range groups {
		for _, s := range g.sites {
			// A site that requires sign-in or client certificates is never served without TLS.
			if s.AllowHTTP && s.SignIn == nil && g.profile.ClientCAPEM == "" {
				hosts = append(hosts, c.virtualHost(s, "http"))
				continue
			}
			to := &routev3.RedirectAction{SchemeRewriteSpecifier: &routev3.RedirectAction_HttpsRedirect{HttpsRedirect: true},
				ResponseCode: routev3.RedirectAction_PERMANENT_REDIRECT}
			if p := c.publicPort(); p != 443 {
				to.PortRedirect = u32(p).Value
			}
			hosts = append(hosts, &routev3.VirtualHost{Name: s.ID, Domains: s.Hostnames, Routes: []*routev3.Route{{
				Match: everyPath(), Action: &routev3.Route_Redirect{Redirect: to}}}})
		}
	}
	return table("http", append(hosts, fixed("unknown", []string{"*"}, 404, "No site has this hostname.\n")))
}

func (c *compiler) publicPort() int {
	if c.Config.Settings.PublicHTTPSPort == 0 {
		return 443
	}
	return c.Config.Settings.PublicHTTPSPort
}

func everyPath() *routev3.RouteMatch {
	return &routev3.RouteMatch{PathSpecifier: &routev3.RouteMatch_Prefix{Prefix: "/"}}
}

func respond(status uint32, body string) *routev3.Route_DirectResponse {
	return &routev3.Route_DirectResponse{DirectResponse: &routev3.DirectResponseAction{Status: status, Body: inline(body)}}
}

func fixed(name string, domains []string, status uint32, body string) *routev3.VirtualHost {
	return &routev3.VirtualHost{Name: name, Domains: domains, Routes: []*routev3.Route{{Match: everyPath(), Action: respond(status, body)}}}
}

func setHeader(name, value string) *corev3.HeaderValueOption {
	return &corev3.HeaderValueOption{Header: &corev3.HeaderValue{Key: name, Value: value},
		AppendAction: corev3.HeaderValueOption_OVERWRITE_IF_EXISTS_OR_ADD}
}

func (c *compiler) virtualHost(s model.Site, scheme string) *routev3.VirtualHost {
	v := &routev3.VirtualHost{Name: s.ID, Domains: s.Hostnames, TypedPerFilterConfig: c.siteFilters(s, scheme)}
	if scheme == "https" {
		if hsts := c.tls[s.TLSID].HSTSSecs; hsts > 0 {
			v.ResponseHeadersToAdd = append(v.ResponseHeadersToAdd, setHeader("strict-transport-security", fmt.Sprintf("max-age=%d", hsts)))
		}
		if c.Config.Settings.HTTP3 {
			v.ResponseHeadersToAdd = append(v.ResponseHeadersToAdd, setHeader("alt-svc", fmt.Sprintf(`h3=":%d"; ma=86400`, c.publicPort())))
		}
	}
	if s.MaintenanceOn {
		v.Routes = []*routev3.Route{{Match: everyPath(), Action: respond(503, "Down for maintenance. Please try again soon.\n")}}
		return v
	}
	v.Routes = []*routev3.Route{noClimbing()}
	if s.SignIn != nil {
		if !c.signInRoutes(s, v.TypedPerFilterConfig) {
			v.Routes = []*routev3.Route{{Match: everyPath(), Action: respond(503, "Sign-in for this site is not set up.\n")}}
			return v
		}
		// Comes before them, so that no rule can take these paths away from the sign-in.
		v.Routes = append(v.Routes, &routev3.Route{Match: &routev3.RouteMatch{PathSpecifier: &routev3.RouteMatch_Prefix{Prefix: ownPaths}},
			Action: respond(404, "There is no such page.\n")})
	}
	for _, r := range s.Rules {
		v.Routes = append(v.Routes, c.ruleRoutes(s, r, scheme)...)
	}
	v.Routes = append(v.Routes, c.forward(s, model.Rule{PoolID: s.PoolID}, everyPath(), scheme))
	return v
}

// forwardedHeaders replace whatever the client sent; %-commands are Envoy's own.
func (c *compiler) forwardedHeaders(scheme string) []*corev3.HeaderValueOption {
	port := "80"
	if scheme == "https" {
		port = strconv.Itoa(c.publicPort())
	}
	return []*corev3.HeaderValueOption{
		setHeader("x-forwarded-port", port),
		setHeader("x-forwarded-for", "%DOWNSTREAM_REMOTE_ADDRESS_WITHOUT_PORT%"),
		setHeader("x-real-ip", "%DOWNSTREAM_REMOTE_ADDRESS_WITHOUT_PORT%"),
		setHeader("x-forwarded-proto", scheme),
	}
}

func (c *compiler) requestHeaders(r model.Rule, scheme string) []*corev3.HeaderValueOption {
	out := c.forwardedHeaders(scheme)
	for _, name := range slices.Sorted(maps.Keys(r.SetHeaders)) {
		out = append(out, setHeader(strings.ToLower(name), strings.ReplaceAll(r.SetHeaders[name], "%", "%%")))
	}
	return out
}
