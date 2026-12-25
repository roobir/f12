package compile

// What a visitor sees who is kept out: a page with a support ID to pass on. Envoy makes it, so it is
// the same for everything that refuses a request before it reaches an app. Answers of apps stay as they are.

import (
	_ "embed"
	"strings"

	accesslogv3 "github.com/envoyproxy/go-control-plane/envoy/config/accesslog/v3"
	corev3 "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	celv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/access_loggers/filters/cel/v3"
	hcmv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/network/http_connection_manager/v3"
)

//go:embed blocked.html
var blockedPage string

const (
	requestID   = "%REQ(X-REQUEST-ID)%" // sanitize removes what visitors send, so Envoy always makes it
	blockedTime = "%START_TIME(%Y-%m-%d %H:%M:%S)% UTC"
	blockedJSON = `{"error":"TITLE","supportId":"SUPPORT-ID","time":"TIME"}` + "\n"

	// Programs that speak gRPC read the status from headers. What a script of the site answers is up to that script.
	notOurs   = `('content-type' in request.headers && request.headers['content-type'].startsWith('application/grpc')) || response.code_details == 'lua_response'`
	wantsPage = `'accept' in request.headers && request.headers['accept'].contains('text/html')`
)

// kinds are tried in this order. The mark before the ID says what kept the visitor out, and web/src/lib/support-id.ts
// reads it. An ID without a mark is of the attack filter, which stores the request.
var kinds = []struct{ mark, when, title, text string }{
	{"L-", `response.code == 403 && response.code_details.startsWith('rbac_access_denied') && !response.code_details.contains('[none]')`, noAccess, passOn},
	{"A-", `response.code == 403 && response.code_details.startsWith('rbac_access_denied')`, noAccess, passOn},
	{"R-", `response.code == 403 && response.code_details == 'direct_response'`, noAccess, passOn},
	{"T-", `response.code == 429`, "Too many requests", "Please wait a moment and try again. If this keeps happening, contact the owner of this site and pass on the support ID."},
	{"", `response.code == 403`, noAccess, passOn},
}

const (
	noAccess = "This request was blocked"
	passOn   = "If you think this is a mistake, contact the owner of this site and pass on the support ID."
)

func (c *compiler) blockedReplies() *hcmv3.LocalReplyConfig {
	// The first match counts. Without a body of its own it leaves the answer alone.
	out := &hcmv3.LocalReplyConfig{Mappers: []*hcmv3.ResponseMapper{{Filter: c.when(notOurs)}}}
	for _, k := range kinds {
		fill := func(text string) string {
			return strings.NewReplacer("TITLE", k.title, "TEXT", k.text, "SUPPORT-ID", k.mark+requestID, "TIME", blockedTime).Replace(text)
		}
		out.Mappers = append(out.Mappers,
			c.reply(k.when+" && "+wantsPage, "text/html; charset=utf-8", fill(blockedPage)),
			c.reply(k.when, "application/json", fill(blockedJSON)))
	}
	return out
}

func (c *compiler) reply(when, contentType, body string) *hcmv3.ResponseMapper {
	return &hcmv3.ResponseMapper{Filter: c.when(when),
		HeadersToAdd: []*corev3.HeaderValueOption{setHeader("cache-control", "no-store")},
		BodyFormatOverride: &corev3.SubstitutionFormatString{ContentType: contentType,
			Format: &corev3.SubstitutionFormatString_TextFormatSource{TextFormatSource: inline(body)}}}
}

func (c *compiler) when(expression string) *accesslogv3.AccessLogFilter {
	return &accesslogv3.AccessLogFilter{FilterSpecifier: &accesslogv3.AccessLogFilter_ExtensionFilter{ExtensionFilter: &accesslogv3.ExtensionFilter{
		Name: "f12.when", ConfigType: &accesslogv3.ExtensionFilter_TypedConfig{TypedConfig: c.pack(&celv3.ExpressionFilter{Expression: expression})}}}}
}
