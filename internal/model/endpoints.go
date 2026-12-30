package model

// Endpoints: what an app answers to. A site with such a list refuses everything else, so an attack that nobody knows yet has
// nothing to reach. The attack filter still searches what the list lets through.

import "encoding/json"

// EndpointList describes one app, or one version of its API. Several sites can use it.
type EndpointList struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	About     string     `json:"about,omitempty"`
	Endpoints []Endpoint `json:"endpoints"`
	// Tracking lets the parameters pass that other sites add to links, see TrackingParameters.
	Tracking bool `json:"tracking,omitempty"`
	// Schemas are JSON Schemas (draft 2020-12) by name, each complete in itself.
	Schemas map[string]json.RawMessage `json:"schemas,omitempty"`
}

// Endpoint is an address with the methods that are fine there. The most specific address decides, in whatever order they stand.
type Endpoint struct {
	// Path has fixed parts, {name} for one part that varies, and may end in * for everything below.
	Path    string   `json:"path"`
	Methods []string `json:"methods"`
	About   string   `json:"about,omitempty"`
	// Learning only reports what does not fit here, whatever the site does.
	Learning bool `json:"learning,omitempty"`
	// Parameters are those in the address, in headers and in cookies. Those of a form are in Body.
	Parameters []Parameter `json:"parameters,omitempty"`
	// AnyParameter lets parameters in the address pass that are not in the list. Unknown headers and cookies always pass.
	AnyParameter bool  `json:"anyParameter,omitempty"`
	Body         *Body `json:"body,omitempty"` // nil refuses a body
	// Level is the filter level here; 0 is that of the site.
	Level    int   `json:"level,omitempty"`
	RulesOff []int `json:"rulesOff,omitempty"`
}

// TrackingParameters is the expression for names that newsletters, search engines and social networks add to links. The filter
// searches their values like all others.
const TrackingParameters = `utm_[a-z_]{1,30}|fbclid|gclid|gclsrc|gbraid|wbraid|dclid|srsltid|_ga|_gl|msclkid|yclid|twclid|ttclid|igsh(?:id)?|` +
	`li_fat_id|lipi|trk|trk[A-Z][A-Za-z]{1,20}|trackingId|mc_cid|mc_eid|mkt_tok|_hsenc|_hsmi`

// Where a parameter is.
const (
	InPath   = "path"
	InQuery  = "query"
	InHeader = "header"
	InCookie = "cookie"
)

// Parameter is one value that visitors send.
type Parameter struct {
	Name string `json:"name"`
	In   string `json:"in,omitempty"` // empty in a form
	Type string `json:"type"`
	// Min and Max limit a whole number, or the length of a text.
	Min      *int64   `json:"min,omitempty"`
	Max      *int64   `json:"max,omitempty"`
	Values   []string `json:"values,omitempty"`  // the only ones, if there are any
	Pattern  string   `json:"pattern,omitempty"` // that the whole value has to match
	Required bool     `json:"required,omitempty"`
	Many     bool     `json:"many,omitempty"` // may be there more than once
}

// Types of a parameter.
const (
	TypeText   = "text"
	TypeWhole  = "whole"  // number
	TypeNumber = "number" // with decimals
	TypeYesNo  = "boolean"
	TypeUUID   = "uuid"
	TypeDate   = "date"
	TypeTime   = "date-time"
	TypeEmail  = "email"
	TypeBase64 = "base64" // the filter searches what is in it
	TypeFile   = "file"   // in a form
)

// ParameterTypes has the expression for each type; text can be anything.
var ParameterTypes = map[string]string{
	TypeText:   "",
	TypeWhole:  `[-+]?[0-9]{1,19}`,
	TypeNumber: `[-+]?(?:[0-9]{1,30}(?:\.[0-9]{0,30})?|\.[0-9]{1,30})(?:[eE][-+]?[0-9]{1,3})?`,
	TypeYesNo:  `(?:true|false|0|1)`,
	TypeUUID:   `[0-9a-fA-F]{8}-(?:[0-9a-fA-F]{4}-){3}[0-9a-fA-F]{12}`,
	TypeDate:   `[0-9]{4}-(?:0[1-9]|1[0-2])-(?:0[1-9]|[12][0-9]|3[01])`,
	TypeTime:   `[0-9]{4}-(?:0[1-9]|1[0-2])-(?:0[1-9]|[12][0-9]|3[01])[Tt ][0-2][0-9]:[0-5][0-9]:[0-6][0-9](?:\.[0-9]{1,9})?(?:[Zz]|[-+][0-2][0-9]:[0-5][0-9])`,
	TypeEmail:  `[A-Za-z0-9.!#$&'*+/=?^_{|}~-]{1,64}@[A-Za-z0-9-]{1,63}(?:\.[A-Za-z0-9-]{1,63}){0,8}`,
	TypeBase64: `(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2,3}={0,2})?|[A-Za-z0-9_-]*={0,2}`,
}

// Body says what an endpoint takes as its content.
type Body struct {
	Types    []string `json:"types"` // such as application/json
	Required bool     `json:"required,omitempty"`
	MaxKB    int      `json:"maxKb,omitempty"` // 0 is no limit of its own
	// Schema names the one in the list that JSON has to fit.
	Schema string `json:"schema,omitempty"`
	// Fields are those of a form; AnyField lets others pass.
	Fields   []Parameter `json:"fields,omitempty"`
	AnyField bool        `json:"anyField,omitempty"`
	// Base64 are fields of JSON, such as json.file, whose content the filter searches. * stands for any part.
	Base64 []string `json:"base64,omitempty"`
}

// EndpointList returns the list with an ID, or nil.
func (c *Config) EndpointList(id string) *EndpointList {
	for i := range c.Endpoints {
		if c.Endpoints[i].ID == id {
			return &c.Endpoints[i]
		}
	}
	return nil
}
