// Package waf turns the attack filter settings of a site into directives for Coraza, which runs
// inside Envoy, and checks them with the same engine before they are published.
package waf

import (
	"fmt"
	"strings"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/patch"
	"github.com/roobir/f12/internal/rulepack"
	"github.com/roobir/f12/internal/waf/attack"
)

// Installation is where a host keeps what the filter needs. The paths are the same on every host.
type Installation struct {
	Active rulepack.Installed // the rules that protect; none where F12 runs without the module
	// Patches are the virtual patches that this F12 knows; nil means those that came with it.
	Patches *patch.Catalogue
	Staged  rulepack.Installed // rules on trial, which only report
	Socket  string             // where the filter reports attacks
}

// Available reports whether sites can be protected here.
func (in Installation) Available() bool { return in.Active.Dir != "" }

// Filter is one of the up to two filters that a request passes.
type Filter struct {
	Rules  rulepack.Installed
	Socket string // empty while only checking
	Trial  bool
	// Patches are the directives of all virtual patches that are not off, for each choice that a site can make.
	Patches map[string]string
	Known   *patch.Catalogue // nil means those that came with F12
	Config  *model.Config    // has the apps; it may be nil
}

// Filters returns the filter that protects and, during a trial, the one that only reports.
func (in Installation) Filters(c *model.Config) []Filter {
	out := []Filter{{Rules: in.Active, Socket: in.Socket, Patches: patchesBySite(in.Catalogue(), c), Known: in.Catalogue(), Config: c}}
	if in.Staged.Dir != "" {
		out = append(out, Filter{Rules: in.Staged, Socket: in.Socket, Trial: true, Known: in.Catalogue(), Config: c})
	}
	return out
}

// prepare is for every request. It follows coraza.conf-recommended of Coraza 3.9.0; compare them when
// Coraza is updated, as some of its security fixes are only there. A backend may skip what stands
// before the content type, such as a space that is not ASCII, so the patterns do the same.
// Binary bodies are not inspected: the Core Rule Set would read them as a form, and find attacks in noise.
// "nolog" matters: the module would otherwise print matched text, passwords included, to the
// container log.
const prepare = `SecRxPreFilter Off
SecRequestBodyAccess On
SecResponseBodyAccess Off
SecArgumentsLimit 1000
SecRequestBodyJsonDepthLimit 512
SecDefaultAction "phase:1,nolog,auditlog,pass"
SecDefaultAction "phase:2,nolog,auditlog,pass"
SecDefaultAction "phase:3,nolog,auditlog,pass"
SecDefaultAction "phase:4,nolog,auditlog,pass"
SecDefaultAction "phase:5,nolog,auditlog,pass"
SecRule REQUEST_HEADERS:Content-Type "@rx (?i)^[^a-z]*(?:application(?:/soap\+|/)|text/)xml" "id:200000,phase:1,t:none,noauditlog,ctl:requestBodyProcessor=XML"
SecRule REQUEST_HEADERS:Content-Type "@rx (?i)^[^a-z]*application/(?:[^\s;,]*\+)?json" "id:200001,phase:1,t:none,noauditlog,ctl:requestBodyProcessor=JSON"
SecRule REQUEST_HEADERS:Content-Type "@rx (?i)^(?:image/(?:png|jpeg|gif|webp|avif|heic)|audio/|video/|application/(?:octet-stream|grpc|x-protobuf|protobuf|pdf|zip|gzip|x-gzip|x-tar|vnd\.docker\.image|vnd\.oci\.image\.layer))" "id:200010,phase:1,t:none,noauditlog,ctl:requestBodyAccess=Off"
` + asText + `
SecAuditEngine RelevantOnly
SecAuditLogRelevantStatus "^(?:400|403|413)$"
SecAuditLogParts AKZ
SecAuditLogType ` + attack.WriterName

// guards refuse what the rules cannot read, and could be fooled with.
const guards = `SecRule URI_PARSE_ERROR "@eq 1" "id:200009,phase:1,t:none,deny,status:400,severity:2,msg:'The address could not be read'"
SecRule ARGUMENTS_LIMIT_REACHED "@eq 1" "id:200004,phase:2,t:none,deny,status:400,severity:2,msg:'More than 1000 parameters'"
SecRule INBOUND_DATA_ERROR "@eq 0" "id:200002,phase:2,t:none,deny,status:400,severity:2,msg:'The request body could not be read',chain"
  SecRule REQBODY_ERROR "!@eq 0" "t:none"
SecRule MULTIPART_STRICT_ERROR "!@eq 0" "id:200003,phase:2,t:none,deny,status:400,severity:2,msg:'The uploaded form is malformed'"
SecRule MULTIPART_PART_HEADERS "@rx (?i)\bname\s*=\s*\x22(?:[^\x22\x5c]|\x5c.)*?\x5c?\bfilename\*?\s*=" "id:200006,phase:2,t:none,deny,status:400,severity:2,msg:'The name of a form field hides the name of a file'"
SecRule MULTIPART_FILENAME_CHARSET "!@rx ^(?:utf-8|iso-8859-1|us-ascii)$" "id:200007,phase:2,t:none,t:lowercase,deny,status:400,severity:2,msg:'The name of a file is written in an unusual character set'"`

// What requests may use. The Core Rule Set allows less by default, and would block ordinary APIs.
// Each entry stands between bars: since 4.32 the rules find nothing in a list without them.
const (
	methods      = "|GET| |HEAD| |POST| |OPTIONS| |PUT| |PATCH| |DELETE|"
	contentTypes = "|application/x-www-form-urlencoded| |multipart/form-data| |text/xml| |application/xml| |application/soap+xml| " +
		"|application/json| |application/x-ndjson| |application/merge-patch+json| |application/json-patch+json| |application/ld+json| " +
		"|application/octet-stream| |application/grpc| |application/grpc+proto| |application/grpc-web| |application/grpc-web+proto| " +
		"|application/x-protobuf| |application/protobuf| |text/plain| |application/pdf| |application/zip| |application/gzip| |application/x-gzip| " +
		"|application/x-tar| |image/png| |image/jpeg| |image/gif| |image/webp| |image/avif| |image/heic| |image/svg+xml| " +
		"|audio/mpeg| |audio/ogg| |audio/webm| |video/mp4| |video/webm| |video/quicktime| |application/vnd.docker.image.rootfs.diff.tar.gzip| " +
		"|application/vnd.docker.distribution.manifest.v2+json| |application/vnd.docker.distribution.manifest.list.v2+json| " +
		"|application/vnd.oci.image.manifest.v1+json| |application/vnd.oci.image.index.v1+json|"
)

// Directives returns the complete rules for a site.
func Directives(s model.Site, p model.WAFProfile, f Filter) string {
	if s.WAF.Mode == model.WAFPatches {
		return onlyPatches(s, p, f)
	}
	engine, limit, trial := "On", "ProcessPartial", ""
	if f.Trial {
		trial = f.Rules.Version
	}
	if s.WAF.Mode != model.WAFBlock || f.Trial {
		engine = "DetectionOnly" // with "Reject", Coraza would block large bodies even then
	} else if p.RejectLarger {
		limit = "Reject"
	}
	allowedMethods, allowedTypes, variables, rules := appSetup(f.app(s))
	lines := []string{prepare, guards, hidden,
		"SecAuditLog " + attack.Target(f.Socket, s.ID, trial),
		"SecRuleEngine " + engine,
		fmt.Sprintf("SecRequestBodyLimit %d", p.BodyKB<<10),
		fmt.Sprintf("SecRequestBodyInMemoryLimit %d", p.BodyKB<<10),
		"SecRequestBodyLimitAction " + limit,
		fmt.Sprintf(`SecAction "id:100000,phase:1,noauditlog,t:none,setvar:tx.crs_setup_version=4000,setvar:tx.crs_xml_attr_inspect=1,setvar:tx.blocking_paranoia_level=%d,`+
			`setvar:tx.inbound_anomaly_score_threshold=%d,setvar:'tx.allowed_methods=%s',setvar:'tx.allowed_request_content_type=%s'%s"`,
			p.Paranoia, p.Threshold, allowedMethods, allowedTypes, variables)}
	lines = append(lines, rules...)
	for i, e := range s.WAF.Exclusions {
		lines = append(lines, exclude(100001+i, e))
	}
	lines = append(lines, f.Patches[s.WAF.Patches]) // they decide alone, so they come before the rules that add up points
	for _, path := range f.Rules.Paths() {
		lines = append(lines, "Include "+path)
	}
	for _, id := range f.Rules.Loud { // these ignore the default action, see base
		lines = append(lines, fmt.Sprintf(`SecRuleUpdateActionById %d "nolog,auditlog"`, id))
	}
	if s.SignIn != nil { // encrypted, so they can look like anything; no app receives them
		lines = append(lines, `SecRuleUpdateTargetById 910000-948999 "!REQUEST_COOKIES:/^__Host-f12-/"`)
	}
	return strings.Join(append(lines,
		// Envoy hands its pseudo-headers to the module as headers. They repeat the address, which has
		// its own checks, so an exclusion for a parameter would not work while they are looked at.
		`SecRuleUpdateTargetById 910000-948999 "!REQUEST_HEADERS:/^:/"`), "\n")
}
