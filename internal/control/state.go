package control

// What is running now. Reading it never waits for a change in progress.

import (
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/waf"
)

func (c *Controller) setActive(s *store.Snapshot) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.active = s
}

func (c *Controller) setMessage(text string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.message = text
}

// Active returns the running snapshot and the last problem.
func (c *Controller) Active() (*store.Snapshot, string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.active, c.message
}

func (c *Controller) filter() waf.Installation {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.rules
}

func (c *Controller) setFilter(rules waf.Installation) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.rules = rules
}

// CanFilter reports whether sites can be protected from attacks here.
func (c *Controller) CanFilter() bool { return c.filter().Available() }

func (c *Controller) reports() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.requests
}

func (c *Controller) setReports(on bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.requests = on
}
