// Package rewrite embeds the two Lua scripts of F12 itself. Those of operators run apart from them, see package script.
package rewrite

import _ "embed"

//go:embed rewrite.lua
var Script string

// Cookies removes the sign-in cookies of F12 before a request goes to an app.
//
//go:embed cookies.lua
var Cookies string
