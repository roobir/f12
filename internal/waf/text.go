package waf

// Bodies that call themselves plain text or lines of JSON. An attacker chooses that name, and many apps read JSON whatever it
// is called. No rule would take such a body apart, so the filter reads it like a form.

// asText marks these requests. For a form, two rules find lines and escaped accents strange; here both are normal, and
// hidden has the part of them that matters.
const asText = `SecRule REQUEST_HEADERS:Content-Type "@rx ` + textual + `" "id:200011,phase:1,t:none,noauditlog,ctl:requestBodyProcessor=URLENCODED,ctl:ruleRemoveById=920540,ctl:ruleRemoveById=921150"`

const textual = `(?i)^[^a-z]*(?:text/plain|application/x-ndjson)`

// Parts of the patterns below. Databases read a comment like a space.
const (
	space   = `(?:[\s\x0b()]|/\*[^*]*\*/)`
	compare = `(?:[=<>]|!=|(?:not` + space + `+)?(?:(?:like|rlike|regexp)` + space + `*['\x22]|in` + space + `*\(|between` + space + `+\S+` + space + `+and\b)|is` + space + `+(?:not` + space + `+)?null)`
	// More than one word follows the quote, because people write 'yes' or 'no' as well.
	afterQuote = `['\x22\\]` + space + `*(?:or|and|xor|\|\||&&)` + space + `*(?:not` + space + `+)?(?:(?:'[^']*'|\x22[^\x22]*\x22|[\w.@]+)` + space + `*` + compare +
		`|(?:'?\d+|true|null)` + space + `*(?:--|#|;|\x22))`
	endOfQuery = `'` + space + `*(?:--(?:[\s\x0b+\x22-]|$)|#\s*\x22|\|\|` + space + `*['\d]|;` + space +
		`*(?:select|insert|update|delete|drop|alter|create|exec|execute|declare|shutdown|waitfor|truncate|merge)\b)`
	alwaysTrue = `\b(?:or|and|xor)` + space + `+['\x22\\]*\d+['\x22\\]*` + space + `*(?:[=<>]|!=)` + space + `*['\x22\\]*\d`
)

// asNumbers are signs that JSON never needs to write as a number: all of ASCII but control characters, and < > & = + ' " and `,
// which some libraries write that way to be safe inside a page. Two backslashes before the u are only text.
const asNumbers = `(?i)(?:^|[^\\])(?:\\\\)*\\u00(?:2[0134589acdef]|3[0-9abf]|[46][1-9a-f]|40|[57][0-9a-f])`

// hidden finds what JSON in such a body can hide: signs written as numbers, and attacks behind the quotes of JSON.
const hidden = `SecRule REQUEST_HEADERS:Content-Type "@rx ` + textual + `" "id:200008,phase:2,t:none,deny,status:403,severity:2,msg:'Text with signs that are written as numbers',chain"
  SecRule ARGS_GET|ARGS_GET_NAMES|REQUEST_COOKIES|REQUEST_BODY "@rx ` + asNumbers + `" "t:none"
SecRule REQUEST_HEADERS:Content-Type "@rx ` + textual + `" "id:200014,phase:2,t:none,deny,status:403,severity:2,msg:'The name of a parameter has several lines',chain"
  SecRule ARGS_GET_NAMES "@rx [\r\n]" "t:none"
SecRule REQUEST_HEADERS:Content-Type "@rx ` + textual + `" "id:200005,phase:2,t:none,deny,status:403,severity:2,msg:'SQL in JSON that is sent as text',chain"
  SecRule REQUEST_BODY "@rx (?m)^\s*[\[{]" "t:none,chain"
    SecRule REQUEST_BODY "@rx (?i)` + afterQuote + `|` + endOfQuery + `|` + alwaysTrue + `" "t:none,t:jsDecode"
SecRule REQUEST_HEADERS:Content-Type "@rx ` + textual + `" "id:200015,phase:2,t:none,deny,status:403,severity:2,msg:'A script in JSON that is sent as text',chain"
  SecRule REQUEST_BODY "@detectXSS" "t:none,t:jsDecode"
SecRule REQUEST_HEADERS:Content-Type "@rx ` + textual + `" "id:200016,phase:2,t:none,deny,status:403,severity:2,msg:'A PHP object in JSON that is sent as text',chain"
  SecRule REQUEST_BODY "@rx (?i)\b[oc]:\+?\d+:\x22[^\x22]+\x22:\+?\d+:\{" "t:none,t:jsDecode"`
