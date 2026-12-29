package waf

// Writing down what an app is asked for: names, lengths and kinds of values, never the values. It travels as an event of the
// filter, see package learn, which reads this again.

import (
	"fmt"
	"strings"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/waf/attack"
)

const (
	// chunk is a little less than what an event keeps of one value.
	chunk  = 190
	chunks = 8
	shape  = "setvar:'tx.f12_shape=%{tx.f12_shape}"
)

// MaxShape is how much of a description the filter passes on.
const MaxShape = chunk * chunks

// Kinds has a letter for each kind of value that the filter can tell from others.
var Kinds = []struct{ Letter, Type string }{{"w", model.TypeWhole}, {"n", model.TypeNumber}, {"b", model.TypeYesNo}, {"u", model.TypeUUID},
	{"d", model.TypeDate}, {"t", model.TypeTime}, {"e", model.TypeEmail}}

// Base64Letter is for text in base64.
const Base64Letter = "s"

// record returns the rules, or nothing if no requests are to be written down. They only look at visitors from the chosen networks,
// as anybody else could teach F12 what an attack needs.
func record(from []string) string {
	if len(from) == 0 {
		return ""
	}
	id := attack.FirstShape + chunks
	next := func() int { id++; return id }
	const quiet = "phase:2,pass,nolog,noauditlog,t:none"
	out := []string{
		fmt.Sprintf(`SecRule REMOTE_ADDR "!@ipMatch %s" "id:%d,%s,skipAfter:F12_SHAPE"`, strings.Join(from, ","), next(), quiet),
		fmt.Sprintf(`SecAction "id:%d,%s,setvar:'tx.f12_shape=;'"`, next(), quiet),
		fmt.Sprintf(`SecRule ARGS_GET|ARGS_POST "@rx ^.*$" "id:%d,%s,t:length,capture,%s%%{MATCHED_VAR_NAME}~%%{TX.0};'"`, next(), quiet, shape),
		fmt.Sprintf(`SecRule FILES_NAMES "@rx ^.{1,100}$" "id:%d,%s,capture,%sFILES:%%{TX.0}~f;'"`, next(), quiet, shape),
	}
	for _, k := range Kinds {
		out = append(out, fmt.Sprintf(`SecRule ARGS_GET|ARGS_POST "@rx ^(?:%s)$" "id:%d,%s,%s%%{MATCHED_VAR_NAME}~%s;'"`, model.ParameterTypes[k.Type], next(), quiet, shape, k.Letter))
	}
	out = append(out, fmt.Sprintf(`SecRule ARGS_GET|ARGS_POST "%s" "id:%d,%s,chain"`, encoded, next(), quiet),
		fmt.Sprintf(`  SecRule MATCHED_VARS "%s" "t:none,t:base64DecodeExt,%s%%{MATCHED_VAR_NAME}~%s;'"`, readable, shape, Base64Letter))
	for i := range chunks {
		skip, least := strings.Repeat(fmt.Sprintf(".{%d}", chunk), i), min(i, 1)
		out = append(out, fmt.Sprintf(`SecRule TX:f12_shape "@rx ^%s(.{%d,%d})" "id:%d,phase:2,pass,tag:'deny',severity:6,t:none,capture,msg:'%%{REQUEST_HEADERS.content-length} %%{REQUEST_HEADERS.content-type}',`+
			`logdata:'Matched Data: x found within SHAPE: %%{TX.1}'"`, skip, least, chunk, attack.FirstShape+i))
	}
	return strings.Join(append(out, "SecMarker F12_SHAPE"), "\n")
}
