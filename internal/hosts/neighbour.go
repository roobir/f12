package hosts

// The proxy container beside a control host joins without help.

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/store"
)

const (
	automaticName = "beside-control"
	automaticOff  = "hosts/automatic-off"
	codeFile      = "code"
)

// AdmitNeighbour keeps a fresh join code in a directory that only the proxy container beside the
// control host can read, so the two find each other without help. It stops for good once an
// administrator removes that host.
func (s *Service) AdmitNeighbour(ctx context.Context, dir, address string) {
	path := filepath.Join(dir, codeFile)
	for {
		if err := s.admit(ctx, path, address); err != nil && ctx.Err() == nil {
			slog.Error("the proxy beside this control host cannot join by itself", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(CodeWorksFor / 3):
		}
	}
}

func (s *Service) admit(ctx context.Context, path, address string) error {
	if _, err := s.store.Secret(ctx, automaticOff); err == nil {
		if err := os.Remove(path); !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	} else if !errors.Is(err, store.ErrNotFound) {
		return err
	}
	code, _, err := invite(ctx, s.store, Invitation{Name: automaticName, Group: model.DefaultGroup, Address: address, WorksFor: CodeWorksFor}, true)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path+".new", []byte(code), 0o600); err != nil {
		return err
	}
	return os.Rename(path+".new", path)
}
