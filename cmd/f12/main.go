// Command f12 is the F12 control plane and administration page.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"time"

	"github.com/roobir/f12/internal/app"
	"github.com/roobir/f12/internal/release"
)

const usage = `Usage: f12 <command>

  serve      run the control plane (normally started by f12-launcher)
  agent      run beside the proxy on a host that only carries traffic (the same)
  sites      ask every site through the proxy of this host, and print the status of each
  version    print the version
  setup-code print the one-time code for the first administrator
  reset-password NAME
             print a temporary password for a user who cannot sign in, and
             turn their one-time codes off
  node token create -name NAME -address ADDRESS [-group GROUP] [-ttl 15m]
             print a code with which another host can join this control host
  node list  list the other hosts
  node revoke NAME
             shut a host out
  bundle export -out FILE
             write settings, certificates and DNS account to an encrypted file
  bundle inspect FILE
             show what is in such a file
  bundle import -replace|-merge [-lab] FILE
             load it as a draft; -lab keeps a copy away from the original's servers
             All three ask for the passphrase, or read it with -passphrase-file FILE.
             The name "-" stands for standard input or output.
  migrate db [-check] [-events]
             copy the SQLite database in /data to the PostgreSQL database in
             F12_DATABASE_URL while F12 is stopped; -check undoes it again,
             -events also copies what the attack filter found
`

func main() {
	args := os.Args[1:]
	switch {
	case slices.Equal(args, []string{"serve"}):
		run(app.Serve)
	case slices.Equal(args, []string{"agent"}):
		run(app.Agent)
	case slices.Equal(args, []string{"version"}):
		fmt.Println(release.Current)
	case slices.Equal(args, []string{"sites"}):
		exit(app.Sites(context.Background(), app.FromEnv(), os.Stdout))
	case slices.Equal(args, []string{"setup-code"}):
		exit(setupCode())
	case len(args) == 2 && args[0] == "reset-password":
		exit(app.ResetPassword(context.Background(), app.FromEnv(), args[1], os.Stdout))
	case len(args) > 1 && args[0] == "node":
		exit(app.Node(context.Background(), app.FromEnv(), args[1:], os.Stdout))
	case len(args) > 1 && args[0] == "bundle":
		exit(app.Bundle(context.Background(), app.FromEnv(), args[1:], os.Stdin, os.Stdout))
	case len(args) > 1 && args[0] == "migrate" && args[1] == "db":
		exit(migrateDatabase(args[2:]))
	default:
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
}

// run keeps a service going until the launcher stops it.
func run(serve func(context.Context, app.Config) error) {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	if err := serve(ctx, app.FromEnv()); err != nil && ctx.Err() == nil {
		slog.Error("F12 stopped", "err", err)
		stop()
		os.Exit(1) //nolint:gocritic // stop has just been called
	}
}

// setupCode gives an F12 that was just started time to make one.
func setupCode() error {
	ctx, stop := context.WithTimeout(context.Background(), 20*time.Second)
	defer stop()
	return app.SetupCode(ctx, app.FromEnv(), os.Stdout)
}

// migrateDatabase undoes everything when it is interrupted.
func migrateDatabase(args []string) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	return app.MigrateDatabase(ctx, app.FromEnv(), args, os.Stdout)
}

func exit(err error) {
	if errors.Is(err, app.ErrUsage) {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "f12:", err)
		os.Exit(1)
	}
}
