package waf

// Attacks that level 1 of the Core Rule Set does not know. Each pattern describes how such an attack has to look, because text
// that only mentions it is normal. TestOwnRules has both for every rule.

import (
	"fmt"
	"strings"
)

// ownRule is one rule. It decides alone, so it must be sure.
type ownRule struct {
	id            int
	message       string
	in            string // the variables it searches; empty means searched
	first         string // what the value has to match as well, if anything
	operator      string
	alternatives  []string
	caseSensitive bool
}

const (
	searched = "ARGS|XML:/*|REQUEST_FILENAME|TX:/^" + plain + "/"
	// ownHeaders are those of an app. The others have rules, or can hold anything, such as a cookie.
	ownHeaders = "REQUEST_HEADERS:/^x-/"
	// startsCommand is the end of a command of the system, and the start of another one. A word, a space and a backtick are how
	// people write about commands.
	startsCommand = `^(?:[^\s;|&\x60]{0,40}\s*(?:;|\|\|?|&&?)|[^\s;|&\x60]{0,40}\x60)[\s+]*`
	// oddNumber is one that nobody needs to calculate a time or a size.
	oddNumber = `\d{3,}[13579]`
	number    = `['\x22]?\d+['\x22]?`
)

var own = []ownRule{
	{id: 200030, message: "A script that calls a function in an unusual way", alternatives: []string{
		`\((?:alert|confirm|prompt|eval)\)[(\x60]`,
		`(?:^|[^.\w]|\bwindow\.)(?:alert|confirm|prompt|eval)\s*(?:\?\.\s*\(|\.\s*(?:call|apply|bind)\s*[(\x60])`,
		// An event of a page, with the bracket of the call written as an entity.
		`\bon(?:error|load|click|focus\w*|blur|input|toggle|mouse\w+|pointer\w+|key\w+|animation\w+|transition\w+)\s*=[^=<>\r\n]{0,60}&(?:amp;)*(?:lpar\b|#0*40\b|#x0*28\b)`,
	}},
	{id: 200031, message: "Code for a database without SQL, which only waits", alternatives: []string{
		`;\s*(?:var|let|const)\s+\w+\s*=\s*new\s+Date\s*\(\s*\)\s*;\s*(?:do|while)\b`,
	}},
	// A whole search starts with a bracket. It is normal in the settings of an app.
	{id: 200032, message: "A search in a directory (LDAP) is changed", alternatives: []string{
		`^[^(\r\n]{0,80}\*\s*\)*\s*\(\s*[|&]\s*\(\s*[\w.;-]+\s*[~<>]?=`,
		`\buserPassword\s*:[\w.]*\s*:=`,
	}},
	{id: 200033, message: "Commands for a mail server", caseSensitive: true, alternatives: []string{
		`[\r\n]\s*(?i:RCPT TO|MAIL FROM)\s*:\s*<?[^\s@<>]+@`,
		`[\r\n]\s*[A-Z]{1,4}\d{1,6} (?:CAPABILITY|LOGOUT|FETCH \d+|STORE \d+ [+-]?FLAGS)\s*(?:[\r\n(]|$)`,
		`[\r\n](?:DATA|RSET|QUIT)\r?\n(?:Subject:|From:|To:|\.\r?\n)`,
		`^\s*[\r\n]+(?:QUIT|RSET|LOGOUT)[\r\n]+\s*$`,
	}},
	{id: 200034, message: "A calculation that tests whether a template runs it", alternatives: []string{
		`(?:\{\{|[$#@*]\{|<%=)\s*(?:7\s*\*\s*7|['\x22]\d+['\x22]\s*\*\s*` + number + `|` + number + `\s*\*\s*['\x22]\d+['\x22]|` +
			oddNumber + `\s*\*\s*\d+|\d+\s*\*\s*` + oddNumber + `)\s*(?:\}|%>)`,
	}},
	{id: 200035, message: "A command of the system after the end of another one", alternatives: []string{
		startsCommand + `(?:wget|curl|fetch)[\s+]+(?:-[\w-]+[\s+]+(?:[^\s-]\S*[\s+]+)?|-[\s+]+){0,6}(?:https?|ftp)://`,
		startsCommand + `(?:getent|nslookup|dig)(?:[\s+]+[\w@.=+-]+){0,4}[\s+]+[\w-]+\.[\w.-]*\w`,
		startsCommand + `set\s+/a\s*[\w(]`,
		`!!python/object/(?:new|apply):`,
		// A name whose letters are in circles.
		`\b(?:wget|curl)\s[^\r\n]{0,80}://[^\s/]{0,80}\xe2(?:\x92[\xb6-\xbf]|\x93[\x80-\xa9])`,
	}},
	{id: 200036, message: "A folder of the system itself, by its network name", alternatives: []string{
		`^\s*\\\\(?:::1|127\.\d+\.\d+\.\d+|localhost|[.?])\\(?:[a-z]\$|admin\$|globalroot)`,
	}},
	{id: 200037, message: "A line end in letters that some programs cut in half", alternatives: []string{
		`\xe5\x98[\x8a\x8d]\s*(?:Set-Cookie|Location|Content-[a-z]+|X-[a-z-]+)\s*:`,
	}},
	{id: 200038, message: "A program that looks for holes", in: "REQUEST_HEADERS:User-Agent|REQUEST_HEADERS:Referer|" + ownHeaders + "|" + searched, alternatives: []string{
		`\.(?:burpcollaborator\.net|oastify\.com|interact\.sh|oast\.(?:fun|pro|live|me|site|online))\b`,
		`^[\w.-]+\.nasl\b`,
	}},
	// Short names of commands are also words and countries, so they need more.
	{id: 200039, message: "A command of the system in a header", in: ownHeaders, alternatives: []string{
		`(?:;|\|\|?|&&|\x60|\$\()\s*(?:whoami|uname|wget|curl)(?:\s+[-/'\x22\w]|\s*[\x60)]|$)`,
		`(?:\|\||&&|\x60|\$\()\s*(?:cat|ls|id|nc|bash|sh|ping|sleep)(?:\s+[-/'\x22\w]|\s*[\x60)]|$)`,
		`[;|]\s*(?:cat\s+[~/.]|(?:ls|nc|ping)\s+-[a-z]|(?:ba)?sh\s+-[ci]|sleep\s+\d)`,
	}},
	{id: 200040, message: "SQL in a header", in: ownHeaders, operator: "@detectSQLi",
		first: `(?i)^[^\[{].*(?:'|--\s|/\*|\b(?:union\s+(?:all\s+)?select|select\b.{1,40}\bfrom|(?:pg_)?sleep\s*\(|waitfor\s+delay|benchmark\s*\())`},
	// Elsewhere the Core Rule Set finds these.
	{id: 200041, message: "Code for a database without SQL in the address", in: "REQUEST_FILENAME", alternatives: []string{
		`[,{;]\s*['\x22]?\$(?:where|or|nor|and|regex|expr)['\x22]?\s*:\s*['\x22\[{/]`,
		`\bdb\.\w{1,40}\.(?:insert|find|remove|drop|update|delete|aggregate)(?:One|Many)?\s*\(`,
	}},
}

// IsOwnRule reports whether a rule of F12 itself found an attack.
func IsOwnRule(id int) bool { return id >= 200_030 && id < 200_050 }

// ownRules are the directives. Parameters are decoded once more, as in the Core Rule Set, because many apps do. In a header that
// would turn each plus sign into a space.
// They are for sites that use the Core Rule Set, and refuse at every level.
var ownRules = func() string {
	var out []string
	for _, s := range own {
		in, operator, decoded := s.in, s.operator, ""
		if in == "" {
			in, decoded = searched, "t:urlDecodeUni,"
		}
		if operator == "" {
			operator = "@rx (?:" + strings.Join(s.alternatives, "|") + ")"
			if !s.caseSensitive {
				operator = "@rx (?i)(?:" + strings.Join(s.alternatives, "|") + ")"
			}
		}
		rule := fmt.Sprintf(`"id:%d,phase:2,t:none,%sdeny,status:403,severity:2,msg:'%s'`, s.id, decoded, s.message)
		if s.first == "" {
			out = append(out, fmt.Sprintf(`SecRule %s "%s" %s"`, in, operator, rule))
			continue
		}
		out = append(out, fmt.Sprintf("SecRule %s \"@rx %s\" %s,chain\"\n  SecRule MATCHED_VARS \"%s\" \"t:none\"", in, s.first, rule, operator))
	}
	return strings.Join(out, "\n")
}()
