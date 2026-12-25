package bundle

// Summary is what people see before they import. It holds no secrets.
type Summary struct {
	Version      string   `json:"version"`
	CreatedAt    int64    `json:"createdAt"`
	Sites        []string `json:"sites"`
	Pools        []string `json:"pools"`
	Certificates []string `json:"certificates"` // every name
	Provider     string   `json:"provider"`     // of DNS; empty if there is none
}

// Summary describes the content.
func (b *Bundle) Summary() Summary {
	s := Summary{Version: b.Version, CreatedAt: b.CreatedAt, Sites: []string{}, Pools: []string{}, Certificates: []string{}}
	for _, x := range b.Config.Sites {
		s.Sites = append(s.Sites, x.Name)
	}
	for _, p := range b.Config.Pools {
		s.Pools = append(s.Pools, p.Name)
	}
	for _, c := range b.Certificates {
		s.Certificates = append(s.Certificates, c.Names...)
	}
	if b.ACME != nil {
		s.Provider = b.ACME.Account.Provider
	}
	return s
}
