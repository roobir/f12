package compile

// Answers that send visitors elsewhere.

import (
	"net/url"

	routev3 "github.com/envoyproxy/go-control-plane/envoy/config/route/v3"
)

func redirect(to string) *routev3.RedirectAction {
	a := &routev3.RedirectAction{ResponseCode: routev3.RedirectAction_FOUND}
	u, err := url.Parse(to)
	if err != nil || u.Host == "" {
		a.PathRewriteSpecifier = &routev3.RedirectAction_PathRedirect{PathRedirect: to}
		return a
	}
	a.HostRedirect = u.Host
	a.SchemeRewriteSpecifier = &routev3.RedirectAction_SchemeRedirect{SchemeRedirect: u.Scheme}
	if u.Path != "" || u.RawQuery != "" {
		a.PathRewriteSpecifier = &routev3.RedirectAction_PathRedirect{PathRedirect: u.RequestURI()}
	}
	return a
}
