# Contributing

- Open an issue before a larger change. Then send a pull request to `main`. Tags `vX.Y.Z` are made on `main` only.
- Subject lines are imperative and at most 72 characters; the body says why.
- Files stay under 150 lines (tests may be longer with a `size-exception:` note) and start with what they are for.
- Every change comes with a test that fails without it. Run `go test ./...` and `golangci-lint run ./...`.
- **Database:** a MINOR release may only add. The previous version must keep working on the new schema,
  because a failed update puts it back in charge.
- **Stored objects:** never give an existing field a new meaning, for the same reason.
- **New or updated dependencies:** run `go run ./cmd/f12-release notices` after `npm ci` in `web`, and commit the file it writes.
  A test refuses licences that nobody has allowed yet (`cmd/f12-release/licences.go`). A new version of Envoy also needs `node scripts/envoy-notices.mjs`.
- **Licence:** by sending a contribution you say that you may do so, and you license it under the [MIT licence](LICENSE) of the project. You keep your
  copyright. Name the source and the licence of everything that is not your own work, also of single rules and patterns.
- Add user-visible changes to `CHANGELOG.md` under *Unreleased*.
