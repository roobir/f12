package model

// taken remembers which site uses a hostname or port in each host group. Different groups may
// serve the same hostname, for example one inside and one at the edge.
type taken map[[2]string]string

// claim takes what for all groups of s, or names the site that has it already.
func (t taken) claim(what string, s Site) (other string, dup bool) {
	for _, g := range s.HostGroups() {
		if name, used := t[[2]string{g, what}]; used {
			other, dup = name, true
		}
		t[[2]string{g, what}] = s.Name
	}
	return other, dup
}
