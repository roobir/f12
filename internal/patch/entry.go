package patch

// Entry is what people need to know about a patch, without its rules.
type Entry struct {
	ID      string `json:"id"`
	Product string `json:"product"`
	Effect  string `json:"effect"`
	About   string `json:"about"`
	Group   string `json:"group"`
	Caution string `json:"caution,omitempty"`
	Source  string `json:"source"`
	Rule    int    `json:"rule"` // the number of its first rule
}

// Entries lists all patches.
func (c *Catalogue) Entries() []Entry {
	out := make([]Entry, 0, len(c.Patches))
	for _, p := range c.Patches {
		out = append(out, Entry{p.ID, p.Product, p.Effect, p.About, p.Group, p.Caution, p.Source, p.First()})
	}
	return out
}
