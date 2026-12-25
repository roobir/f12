package app

// The command line for managing hosts. It works beside a running F12, which looks hosts up again
// on every request.

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"slices"
	"text/tabwriter"
	"time"

	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/store"
)

// ErrUsage means the command line made no sense.
var ErrUsage = errors.New("usage")

const maxCodeLife = 24 * time.Hour

// Node runs "f12 node ...".
func Node(ctx context.Context, c Config, args []string, out io.Writer) (err error) {
	var do func(context.Context, *store.Store, io.Writer) error
	switch {
	case len(args) >= 2 && args[0] == "token" && args[1] == "create":
		i, err := parseInvitation(args[2:])
		if err != nil {
			return err
		}
		do = i.create
	case slices.Equal(args, []string{"list"}):
		do = listHosts
	case len(args) == 2 && args[0] == "revoke":
		do = revoke(args[1]).run
	default:
		return ErrUsage
	}
	st, err := c.openExisting(ctx)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, st.Close()) }()
	return do(ctx, st, out)
}

type invitation hosts.Invitation

func parseInvitation(args []string) (*invitation, error) {
	var i invitation
	f := flag.NewFlagSet("", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	f.StringVar(&i.Name, "name", "", "")
	f.StringVar(&i.Address, "address", "", "")
	f.StringVar(&i.Group, "group", model.DefaultGroup, "")
	f.DurationVar(&i.WorksFor, "ttl", hosts.CodeWorksFor, "")
	if f.Parse(args) != nil || f.NArg() > 0 || i.Name == "" || i.Address == "" || i.WorksFor <= 0 || i.WorksFor > maxCodeLife {
		return nil, ErrUsage
	}
	return &i, nil
}

func (i *invitation) create(ctx context.Context, st *store.Store, out io.Writer) error {
	code, until, err := hosts.Invite(ctx, st, hosts.Invitation(*i))
	if err != nil {
		return err
	}
	if err := audit(ctx, st, "created join code", i.Name+" in group "+i.Group); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Join code for %s, works once until %s:\n%s\n", i.Name, until.Format(time.DateTime), code)
	return err
}

type revoke string

func (name revoke) run(ctx context.Context, st *store.Store, _ io.Writer) error {
	list, err := st.Hosts(ctx)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(list, func(h store.Host) bool { return h.Name == string(name) })
	if i < 0 {
		return fmt.Errorf("there is no host %q", string(name))
	}
	if _, err := hosts.Remove(ctx, st, list[i].ID); err != nil {
		return err
	}
	return audit(ctx, st, "removed host", string(name))
}

func listHosts(ctx context.Context, st *store.Store, out io.Writer) error {
	list, err := st.Hosts(ctx)
	if err != nil {
		return err
	}
	w := tabwriter.NewWriter(out, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "NAME\tGROUP\tVERSION\tLAST REPORT") //nolint:errcheck // Flush returns the error
	for _, h := range list {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", h.Name, h.Group, h.Version, time.Unix(h.LastSeen, 0).Format(time.DateTime)) //nolint:errcheck // the same
	}
	return w.Flush()
}

func audit(ctx context.Context, st *store.Store, action, target string) error {
	return st.Audit(ctx, "command line", "container", action, target)
}
