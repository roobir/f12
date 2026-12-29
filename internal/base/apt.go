package base

// What F12 asks of apt, and what it understands of the answers.

import (
	"regexp"
	"strconv"
	"strings"
)

// aptGet has the options for all of it: no questions, own settings of people stay, and patience if something else
// is installing. "upgrade" never removes a package, unlike "full-upgrade".
var aptGet = []string{"apt-get", "-y", "-q", "-o", "DPkg::Lock::Timeout=300", "-o", "Dpkg::Options::=--force-confdef", "-o", "Dpkg::Options::=--force-confold",
	"-o", "Dpkg::Use-Pty=0", "-o", "APT::Status-Fd=3"}

func apt(args ...string) []string { return append(append([]string{}, aptGet...), args...) }

var (
	refresh  = apt("-o", "APT::Update::Error-Mode=any", "update")
	upgrade  = apt("upgrade", "--with-new-pkgs")
	simulate = []string{"apt-get", "-s", "-q", "upgrade", "--with-new-pkgs"}
	repair   = []string{"dpkg", "--configure", "-a", "--force-confdef", "--force-confold"} // after an update that was cut off
	tidy     = []string{"apt-get", "-q", "clean"}
)

// only installs newer versions of some packages. Their names come from apt, never from F12.
func only(packages []Package) []string {
	args := apt("install", "--only-upgrade", "--no-remove", "--")
	for _, p := range packages {
		args = append(args, p.Name)
	}
	return args
}

// Inst libc6 [2.41-12] (2.41-12+deb13u1 Debian-Security:13/stable-security [amd64])
var willInstall = regexp.MustCompile(`^Inst ([a-z0-9][a-z0-9+.:-]*) (?:\[([^\]]*)\] )?\((\S+) (.*?)(?: \[[^\]]*\])?\)`)

// parse reads what "apt-get -s" would do.
func parse(simulation string) []Package {
	out := []Package{}
	for line := range strings.Lines(simulation) {
		if m := willInstall.FindStringSubmatch(line); m != nil {
			out = append(out, Package{Name: m[1], From: m[2], To: m[3], Security: strings.Contains(strings.ToLower(m[4]), "security")})
		}
	}
	return out
}

// progress reads a line of apt's status, such as "pmstatus:libc6:42.5:Unpacking libc6 (arm64)". Downloading is the first
// third of the way.
func progress(line string) (percent int, doing string, ok bool) {
	kind, rest, _ := strings.Cut(strings.TrimSpace(line), ":")
	if kind != "dlstatus" && kind != "pmstatus" {
		return 0, "", false
	}
	// The name of a package can have a colon in it, so the number is what looks like one.
	parts := strings.Split(rest, ":")
	for i := 1; i < len(parts); i++ {
		n, err := strconv.ParseFloat(parts[i], 64)
		if err != nil || !strings.Contains(parts[i], ".") {
			continue
		}
		if n = max(0, min(100, n)) / 3; kind == "pmstatus" {
			n = 100./3 + 2*n
		}
		return int(n), strings.Join(parts[i+1:], ":"), true
	}
	return 0, "", false
}
