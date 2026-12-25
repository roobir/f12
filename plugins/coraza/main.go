// Command coraza builds libf12waf.so, the only Go module F12 loads into Envoy.
// It registers Built On Envoy's Coraza filter ("coraza-waf") with Envoy's dynamic module SDK, and
// what F12 adds to Coraza.
// Two Go runtimes in one process are unsafe, so any later Go filter must be registered here too.
package main

import (
	_ "github.com/envoyproxy/envoy/source/extensions/dynamic_modules/sdk/go/abi"
	_ "github.com/tetratelabs/built-on-envoy/extensions/composer/waf/embedded"

	"github.com/roobir/f12/internal/waf"
)

func init() { waf.Register() }

func main() {}
