// Command f12-release is the owner's offline tool: it creates the release key and signs the
// manifest of a new version. CI builds the binaries but never sees the private key.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/roobir/f12/internal/patch"
	"github.com/roobir/f12/internal/release"
	"github.com/roobir/f12/internal/rulepack"
	"github.com/roobir/f12/internal/store"
)

const usage = `Usage:
  f12-release keygen -key FILE
      Create a release key. Keep FILE offline; put the printed public key in deploy/release-keys.txt.
  f12-release sign -key FILE -dir DIR -version X.Y.Z -engine ENGINE -changelog FILE
      Write manifest.json and manifest.sig for the binaries named f12-OS-ARCH in DIR, and SHA256SUMS
      with SHA256SUMS.sig for the packages named f12_OS_ARCH.tar.gz, which deploy/lxc installs.
  f12-release rules -key FILE -dir DIR -min X.Y.Z -changelog FILE [-urgent]
      Pack and sign the firewall rules that scripts/fetch-rules.sh put in DIR, as DIR/f12-rules-VERSION.tar.gz.
  f12-release patches -key FILE -dir DIR -min X.Y.Z -changelog FILE
      Check and sign the virtual patches in internal/patch/catalogue.json, as DIR/f12-patches-VERSION.json.
  f12-release notices
      Write THIRD_PARTY_NOTICES.txt. Run it in the repository, after "npm ci" in web. It needs no key.
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "f12-release:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New("missing command; see -h")
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.Usage = func() { fmt.Fprint(os.Stderr, usage) }
	keyFile := flags.String("key", "", "")
	dir := flags.String("dir", "", "")
	version := flags.String("version", "", "")
	engine := flags.String("engine", "", "")
	changelog := flags.String("changelog", "", "")
	minimum := flags.String("min", "", "")
	urgent := flags.Bool("urgent", false, "")
	valid := flags.Duration("valid", 180*24*time.Hour, "")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if args[0] == "notices" {
		return writeNotices(context.Background(), ".")
	}
	if *keyFile == "" {
		return errors.New("-key is required")
	}
	switch args[0] {
	case "keygen":
		return keygen(*keyFile)
	case "sign", "rules", "patches":
		notes, err := os.ReadFile(*changelog)
		if err != nil {
			return fmt.Errorf("read the changelog: %w", err)
		}
		text, now := strings.TrimSpace(string(notes)), time.Now().UTC().Truncate(time.Second)
		if args[0] == "rules" {
			return signRules(*keyFile, *dir, rulepack.Manifest{Released: now, Expires: now.Add(*valid), MinF12: *minimum, Urgent: *urgent, Changelog: text})
		}
		if args[0] == "patches" {
			return signPatches(*keyFile, *dir, patch.Offer{Released: now, Expires: now.Add(*valid), MinF12: *minimum, Changelog: text})
		}
		if *engine == "" {
			return errors.New("-engine is required")
		}
		return sign(*keyFile, *dir, release.Manifest{Product: release.Product, Version: *version, Released: now, Expires: now.Add(*valid),
			Engine: *engine, Schema: store.SchemaVersion(), Changelog: text})
	}
	return fmt.Errorf("unknown command %q; see -h", args[0])
}

func sign(keyFile, dir string, m release.Manifest) error {
	if _, err := release.ParseVersion(m.Version); err != nil {
		return err
	}
	key, err := readKey(keyFile)
	if err != nil {
		return err
	}
	files, err := filepath.Glob(filepath.Join(dir, "f12-*-*"))
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no f12-OS-ARCH binaries in %q", dir)
	}
	m.Artifacts = map[string]release.Artifact{}
	for _, path := range files {
		a, err := describe(path)
		if err != nil {
			return err
		}
		m.Artifacts[strings.Replace(strings.TrimPrefix(a.File, "f12-"), "-", "/", 1)] = a
	}
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	signature := release.Sign(raw, key)
	return errors.Join(signPackages(dir, m.Version, key),
		os.WriteFile(filepath.Join(dir, release.ManifestName), raw, 0o644),                     //nolint:gosec // public
		os.WriteFile(filepath.Join(dir, release.SignatureName), []byte(signature+"\n"), 0o644)) //nolint:gosec // public
}

func describe(path string) (release.Artifact, error) {
	f, err := os.Open(path)
	if err != nil {
		return release.Artifact{}, err
	}
	defer f.Close()
	h := sha256.New()
	size, err := io.Copy(h, f)
	return release.Artifact{File: filepath.Base(path), SHA256: hex.EncodeToString(h.Sum(nil)), Size: size}, err
}
