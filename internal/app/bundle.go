package app

// The command line for bundles. It works beside a running F12: an import only changes the draft
// and adds certificates, which take effect when someone publishes.

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/roobir/f12/internal/acme"
	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/bundle"
	"github.com/roobir/f12/internal/store"
)

type bundleCommand struct {
	do, file, passphraseFile string
	replace                  bool
	options                  bundle.Options
	in                       *os.File
	out                      io.Writer
}

// Bundle runs "f12 bundle ...".
func Bundle(ctx context.Context, c Config, args []string, in *os.File, out io.Writer) (err error) {
	b, err := parseBundle(args)
	if err != nil {
		return err
	}
	b.in, b.out = in, out
	if b.do == "inspect" {
		return b.inspect()
	}
	st, err := c.openExisting(ctx)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, st.Close()) }()
	m := acme.NewManager(st, nil) // only for the account; it does not order anything here
	if b.do == "export" {
		return b.export(ctx, st, m)
	}
	return b.load(ctx, st, m)
}

func parseBundle(args []string) (*bundleCommand, error) {
	b := &bundleCommand{do: args[0]}
	f := flag.NewFlagSet("", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	f.StringVar(&b.passphraseFile, "passphrase-file", "", "")
	files := 1
	switch b.do {
	case "export":
		f.StringVar(&b.file, "out", "", "")
		files = 0
	case "import":
		f.BoolVar(&b.replace, "replace", false, "")
		f.BoolVar(&b.options.Merge, "merge", false, "")
		f.BoolVar(&b.options.Lab, "lab", false, "")
	}
	if !slices.Contains([]string{"export", "inspect", "import"}, b.do) || f.Parse(args[1:]) != nil || f.NArg() != files || (b.do == "import" && b.replace == b.options.Merge) {
		return nil, ErrUsage
	}
	if files == 1 {
		b.file = f.Arg(0)
	}
	if b.file == "" || (b.do != "export" && b.file == "-" && b.passphraseFile == "") { // standard input cannot be both
		return nil, ErrUsage
	}
	return b, nil
}

func (b *bundleCommand) export(ctx context.Context, st *store.Store, m *acme.Manager) error {
	passphrase, err := b.passphrase(true)
	if err != nil {
		return err
	}
	if err := auth.CheckPassword(passphrase); err != nil {
		return fmt.Errorf("passphrase: %w", err)
	}
	content, err := bundle.Collect(ctx, st, m)
	if err != nil {
		return err
	}
	data, err := content.Seal(passphrase)
	if err := errors.Join(err, audit(ctx, st, "exported a bundle", "")); err != nil {
		return err
	}
	if b.file == "-" {
		_, err = b.out.Write(data)
		return err
	}
	f, err := os.OpenFile(b.file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	return errors.Join(err, f.Close())
}

func (b *bundleCommand) open() (*bundle.Bundle, error) {
	read := func() ([]byte, error) { return os.ReadFile(b.file) }
	if b.file == "-" {
		read = func() ([]byte, error) { return io.ReadAll(b.in) }
	}
	data, err := read()
	if err != nil {
		return nil, err
	}
	passphrase, err := b.passphrase(false)
	if err != nil {
		return nil, err
	}
	return bundle.Open(data, passphrase)
}

func (b *bundleCommand) inspect() error {
	content, err := b.open()
	if err != nil {
		return err
	}
	s := content.Summary()
	list := func(names []string) string { return fmt.Sprint(len(names), "  ", strings.Join(names, ", ")) }
	_, err = fmt.Fprintf(b.out, "Made by F12 %s on %s\nSites:        %s\nPools:        %s\nCertificates: %s\nDNS provider: %s\n",
		s.Version, time.Unix(s.CreatedAt, 0).Format(time.DateTime), list(s.Sites), list(s.Pools), list(s.Certificates), s.Provider)
	return err
}

func (b *bundleCommand) load(ctx context.Context, st *store.Store, m *acme.Manager) error {
	content, err := b.open()
	if err != nil {
		return err
	}
	notes, err := content.Import(ctx, st, m, b.options)
	if err != nil {
		return err
	}
	if err := audit(ctx, st, "imported a bundle", ""); err != nil {
		return err
	}
	_, err = fmt.Fprintln(b.out, strings.Join(append(notes, "Loaded as a draft. Review and publish it in the web interface."), "\n"))
	return err
}
