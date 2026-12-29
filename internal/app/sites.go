package app

import (
	"context"
	"fmt"
	"io"
	"net"
	"strconv"

	"github.com/roobir/f12/internal/engine"
)

// Sites asks every site through the proxy on this host, and prints one line for each: the status and the name.
// f12-lxc.sh compares them before and after it changed a container.
func Sites(ctx context.Context, c Config, out io.Writer) error {
	if c.Mode == ModeControl {
		return nil // it has no proxy
	}
	names, err := engine.Hosts(ctx, engine.AdminSocket(c.RunDir))
	if err != nil {
		return fmt.Errorf("the proxy of this host does not run: %w", err)
	}
	address := c.Bind
	if ip := net.ParseIP(address); ip == nil || ip.IsUnspecified() {
		address = "127.0.0.1"
	}
	at := func(port int) string { return net.JoinHostPort(address, strconv.Itoa(port)) }
	for _, a := range engine.Ask(ctx, names, at(c.HTTPSPort), at(c.HTTPPort)) {
		if _, err := fmt.Fprintf(out, "%03d %s\n", a.Status, a.Host); err != nil {
			return err
		}
	}
	return nil
}
