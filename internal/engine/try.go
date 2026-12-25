package engine

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"strings"
	"time"
)

const tryLimit = 5 * time.Second

// ErrCannotTry means that this F12 has no Envoy that could check a script.
var ErrCannotTry = errors.New("scripts cannot be checked on this host")

// DefaultBinary is where the image has Envoy.
const DefaultBinary = "/usr/local/bin/envoy"

// TryLua loads a Lua program in an Envoy of its own, which serves nothing and ends at once. It returns
// the message of the program if that failed. The directory is for a file that lives as long.
func TryLua(ctx context.Context, envoy, dir, program string) (string, error) {
	if envoy == "" {
		return "", ErrCannotTry
	}
	type m = map[string]any
	type l = []any
	const filters = "type.googleapis.com/envoy.extensions.filters."
	raw, err := json.Marshal(m{"static_resources": m{"listeners": l{m{"name": "try", "address": m{"pipe": m{"path": "/nowhere"}},
		"filter_chains": l{m{"filters": l{m{"name": "http", "typed_config": m{"stat_prefix": "try", "route_config": m{},
			"@type": filters + "network.http_connection_manager.v3.HttpConnectionManager", "http_filters": l{
				m{"name": "lua", "typed_config": m{"@type": filters + "http.lua.v3.Lua", "default_source_code": m{"inline_string": program}}},
				m{"name": "router", "typed_config": m{"@type": filters + "http.router.v3.Router"}}}}}}}}}}}})
	if err != nil {
		return "", err
	}
	f, err := os.CreateTemp(dir, "f12-try-*.json")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(raw)
	if err := errors.Join(err, f.Close()); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, tryLimit)
	defer cancel()
	cmd := exec.CommandContext(ctx, envoy, "--mode", "validate", "-c", f.Name(), "--log-level", "critical", "--log-format", "%v") //nolint:gosec // the path comes from the image
	cmd.Env = []string{}
	out, err := cmd.CombinedOutput()
	if err == nil {
		return "", nil
	}
	_, message, found := strings.Cut(string(out), "script load error: ")
	if ctx.Err() != nil || !found {
		return "", errors.Join(ErrCannotTry, err)
	}
	return strings.TrimSpace(message), nil
}
