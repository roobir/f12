package waf

// What the filter has to know about some kinds of apps. The Core Rule Set takes their normal requests for
// attacks: WebDAV has methods of its own, and synchronised files and code can contain anything and have any name.
// Every rule here names the requests it is for, so everything else is checked as on other sites.

import (
	"strings"

	"github.com/roobir/f12/internal/model"
)

const (
	davMethods = " |PROPFIND| |PROPPATCH| |REPORT| |SEARCH| |MKCOL| |MKCALENDAR| |COPY| |MOVE| |LOCK| |UNLOCK|"
	// Those of the Core Rule Set, without "lock-token" and "if", which WebDAV locks files with.
	davRestricted = "/content-encoding/ /proxy/ /content-range/ /x-http-method-override/ /x-http-method/ /x-method-override/ /x-middleware-subrequest/ /expect/"
	// The same without "content-encoding": git compresses long requests.
	gitRestricted = "/proxy/ /lock-token/ /content-range/ /if/ /x-http-method-override/ /x-http-method/ /x-method-override/ /x-middleware-subrequest/ /expect/"

	// These rules look for names of files that nobody should ask for. Here such files belong to the person who asks.
	anyFileName = "ctl:ruleRemoveById=920440,ctl:ruleRemoveTargetById=930120;REQUEST_FILENAME,ctl:ruleRemoveTargetById=930130;REQUEST_FILENAME," +
		"ctl:ruleRemoveTargetById=932130;REQUEST_FILENAME,ctl:ruleRemoveTargetById=932160;REQUEST_FILENAME,ctl:ruleRemoveTargetById=933150;REQUEST_FILENAME," +
		"ctl:ruleRemoveTargetById=933210;REQUEST_FILENAME,ctl:ruleRemoveTargetById=942120;REQUEST_FILENAME"
	// A stored file is not a request to the app. The type is that of the file, so it says nothing either.
	anyBody = "ctl:requestBodyAccess=Off,ctl:ruleRemoveById=920420"
)

// The rules must stand before those of the Core Rule Set. IDs from 100,000 to 199,999 are for local use, and those
// from 100,001 on belong to the exceptions of a site.
var appRules = map[string]string{
	model.AppDAV: `SecRule REQUEST_FILENAME "@rx ^(?:/[^/.]+)*/(?:remote|public)\.php/(?:dav|webdav)(?:/|$)" "id:190001,phase:1,t:none,t:urlDecodeUni,noauditlog,` + anyFileName + `"
SecRule REQUEST_FILENAME "@rx ^(?:/[^/.]+)*/(?:remote|public)\.php/(?:dav|webdav)/" "id:190002,phase:1,t:none,t:urlDecodeUni,noauditlog,chain"
  SecRule REQUEST_METHOD "@streq PUT" "t:none,` + anyBody + `"
SecRule REQUEST_FILENAME "@rx ^(?:/[^/.]+)*/remote\.php/dav/bulk$" "id:190003,phase:1,t:none,noauditlog,chain"
  SecRule REQUEST_METHOD "@streq POST" "t:none,` + anyBody + `"`,

	model.AppGit: `SecRule REQUEST_FILENAME "@rx [^/]\.git/(?:info/refs|info/lfs/|git-upload-pack$|git-receive-pack$)" "id:190011,phase:1,t:none,noauditlog,ctl:ruleRemoveTargetById=930130;REQUEST_FILENAME"
SecRule REQUEST_FILENAME "@rx ^(?:/[^/]+){2,}/git-(?:upload|receive)-pack$" "id:190012,phase:1,t:none,noauditlog,chain"
  SecRule REQUEST_METHOD "@streq POST" "t:none,chain"
  SecRule REQUEST_HEADERS:Content-Type "@rx ^application/x-git-(?:upload|receive)-pack-request$" "t:none,` + anyBody + `,setvar:'tx.restricted_headers_basic=` + gitRestricted + `'"
SecRule REQUEST_FILENAME "@rx ^(?:/[^/]+){2,}/(?:-/)?(?:src|raw|media|blame|blob|tree|render|commits|_edit|_new|_delete|_preview|edit|new)/" "id:190013,phase:1,t:none,t:urlDecodeUni,noauditlog,` + anyFileName + `"
SecRule REQUEST_FILENAME "@rx ^(?:/[^/]+){2,}/(?:-/)?(?:_edit|_new|_preview|edit|new)/" "id:190014,phase:1,t:none,noauditlog,chain"
  SecRule REQUEST_METHOD "@streq POST" "t:none,chain"
  SecRule &ARGS_GET:content "@eq 0" "t:none,ctl:ruleRemoveTargetByTag=OWASP_CRS;ARGS:content,ctl:ruleRemoveTargetByTag=OWASP_CRS;ARGS_POST:content"`,
}

// appSetup returns the variables for the Core Rule Set, and the rules, for the app of a site.
func appSetup(app string) (allowedMethods, allowedTypes, variables string, rules []string) {
	allowedMethods, allowedTypes = methods, contentTypes
	switch app {
	case model.AppDAV:
		allowedMethods += davMethods
		variables = ",setvar:'tx.restricted_headers_basic=" + davRestricted + "'"
	case model.AppGit:
		allowedTypes += " |application/vnd.git-lfs+json|"
	default:
		return allowedMethods, allowedTypes, "", nil
	}
	return allowedMethods, allowedTypes, variables, strings.Split(appRules[app], "\n")
}
