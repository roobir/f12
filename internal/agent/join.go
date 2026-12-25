package agent

// Becoming one of the control host's hosts.

import (
	"context"
	"log/slog"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/pki"
)

// join uses the code to get an identity.
func (a *Agent) join(ctx context.Context) error {
	text, err := a.opt.Code()
	if err != nil {
		return err
	}
	code, err := link.ParseCode(text)
	if err != nil {
		return err
	}
	key, csr, err := request()
	if err != nil {
		return err
	}
	var got link.Certificate
	in := link.JoinRequest{Secret: code.Secret, Request: csr, Version: a.opt.Version, Engine: a.opt.Engine}
	c := newClient(code.Address, pki.Joining(code.Fingerprint))
	defer c.http.CloseIdleConnections()
	if err := c.send(ctx, link.JoinPath, in, &got); err != nil {
		return err
	}
	id, err := next(code.Address, auth.TokenHash(code.Secret), key, got)
	if err != nil {
		return err
	}
	if err := id.save(a.opt.DataDir); err != nil {
		return err
	}
	a.id = id
	slog.Info("this host has joined", "control host", code.Address)
	return nil
}

// hasUnusedCode reports whether someone supplied a code since this host last joined.
func (a *Agent) hasUnusedCode() bool {
	text, err := a.opt.Code()
	if err != nil {
		return false
	}
	code, err := link.ParseCode(text)
	return err == nil && auth.TokenHash(code.Secret) != a.id.CodeHash
}
