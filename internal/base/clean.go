package base

import "strings"

const maxPackages = 5000

// Clean bounds what another host says about its system, before anybody sees it.
func (s *Status) Clean() {
	s.System = clip(s.System, 200)
	s.Packages = append([]Package{}, s.Packages[:min(len(s.Packages), maxPackages)]...) // never nil, for the interface
	for i := range s.Packages {
		p := &s.Packages[i]
		p.Name, p.From, p.To = clip(p.Name, 200), clip(p.From, 200), clip(p.To, 200)
	}
	s.Stale = s.Stale[:min(len(s.Stale), 100)]
	for i := range s.Stale {
		s.Stale[i] = clip(s.Stale[i], 200)
	}
	if j := s.Job; j != nil {
		j.Command, j.Doing, j.Problem, j.Percent = clip(j.Command, 50), clip(j.Doing, maxLine), clip(j.Problem, 2000), max(0, min(100, j.Percent))
		j.Log = append([]string{}, j.Log[max(0, len(j.Log)-maxLog):]...)
		for i := range j.Log {
			j.Log[i] = clip(j.Log[i], maxLine)
		}
	}
}

// clip never leaves half a character behind.
func clip(text string, limit int) string {
	return strings.ToValidUTF8(text[:min(len(text), limit)], "")
}
