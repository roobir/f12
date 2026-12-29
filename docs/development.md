# Development

Needs Go 1.27.5 and Node.js 24. Tests that need more are skipped unless you point to it:

```sh
(cd web && npm ci && npm test && npm run build)              # the interface; build it before Go
go test -tags no_fs_access ./cmd/... ./internal/...          # unit tests
F12_ENVOY=/path/to/envoy go test -tags no_fs_access ./test/e2e   # against a real Envoy 1.40.2
scripts/fetch-rules.sh /tmp/crs /tmp/crs-tests               # with F12_RULES=/tmp/crs: the attack filter's tests
scripts/build-module.sh /tmp/modules                         # with F12_MODULES=/tmp/modules: also inside Envoy
F12_PEBBLE=/path/to/bin go test ./internal/acme              # a real ACME order
node scripts/pin-images.mjs                                  # whether the base images have newer builds
test/upgrade/run.sh                                          # updates a real container under load (Docker)
demo/start.sh                                                # F12 with invented apps and visitors, as in the tour
golangci-lint run ./...
```

| Path | Contents |
|---|---|
| `cmd/` | `f12` (server), `f12-launcher` (PID 1), `f12-release` (offline signing tool) |
| `internal/` | One package per job; each starts with a comment that says which |
| `web/` | The interface: React, Tailwind and Radix, embedded in the `f12` binary |
| `plugins/` | Code that runs inside Envoy |
| `deploy/` | Dockerfile and compose files |
| `demo/` | The world of the tour, and the recorder of its animations (`npm ci && npm run record`) |
| `docs/` | [Design](phase-0-design.md), [releasing](releasing.md) |

F12 is written in Go, because Coraza and the mature Envoy control-plane library exist only there. Its images have glibc,
because Envoy needs it.
