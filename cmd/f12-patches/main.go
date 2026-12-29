// Command f12-patches turns virtual patches of the CrowdSec hub (MIT licence) into the catalogue of F12, and the
// attacks that the hub tests them with into tests of F12. A person reads the result before it is committed:
//
//	go run ./cmd/f12-patches HUB VERSION    HUB is a copy of github.com/crowdsecurity/hub
//
// chosen.json lists which ones F12 takes, in which group, and what to be careful with.
package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/goccy/go-yaml"

	"github.com/roobir/f12/internal/patch"
)

const (
	catalogueFile = "internal/patch/catalogue.json"
	attacksFile   = "internal/patch/testdata/attacks.json"
	sourceURL     = "https://github.com/crowdsecurity/hub/blob/master/appsec-rules/crowdsecurity/"
)

//go:embed chosen.json
var chosenFile []byte

// attacks.json has requests where the hub has none, or only one that a program of its own fills in.
//
//go:embed attacks.json
var attacksWritten []byte

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: f12-patches HUB VERSION")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, "f12-patches:", err)
		os.Exit(1)
	}
}

func run(hub, version string) error {
	var chosen map[string]choice
	if err := json.Unmarshal(chosenFile, &chosen); err != nil {
		return err
	}
	var written map[string][]attack
	if err := json.Unmarshal(attacksWritten, &written); err != nil {
		return err
	}
	numbers, next, err := known()
	if err != nil {
		return err
	}
	out, attacks := patch.Catalogue{Version: version}, map[string][]attack{}
	names := []string{}
	for name := range chosen {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		p, err := convert(hub, name, chosen[name])
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if p.Number = numbers[p.ID]; p.Number == 0 {
			p.Number, next = next, next+1
		}
		out.Patches = append(out.Patches, *p)
		if attacks[p.ID] = written[p.ID]; attacks[p.ID] == nil {
			if attacks[p.ID], err = attacksFor(hub, name); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
	}
	slices.SortFunc(out.Patches, func(a, b patch.Patch) int { return a.Number - b.Number })
	raw, err := json.Marshal(out)
	if err != nil {
		return err
	}
	if _, err := patch.Read(raw); err != nil {
		return err
	}
	return errors.Join(write(catalogueFile, out), write(attacksFile, attacks))
}

func convert(hub, name string, c choice) (*patch.Patch, error) {
	raw, err := os.ReadFile(filepath.Join(hub, "appsec-rules", "crowdsecurity", "vpatch-"+name+".yaml"))
	if err != nil {
		return nil, err
	}
	var f hubFile
	if err := yaml.Unmarshal(raw, &f); err != nil {
		return nil, err
	}
	p := &patch.Patch{ID: name, Group: c.Group, Caution: c.Caution, About: strings.TrimSpace(f.Description), Source: sourceURL + "vpatch-" + name + ".yaml"}
	p.Product, p.Effect, _ = strings.Cut(f.Labels.Label, " - ")
	if c.ID != "" {
		p.ID = c.ID
	}
	if c.Product != "" {
		p.Product = c.Product
	}
	if c.Effect != "" {
		p.Effect = c.Effect
	}
	for _, n := range f.Rules {
		rules, err := n.rules()
		if err != nil {
			return nil, err
		}
		p.Rules = append(p.Rules, rules...)
	}
	if len(c.Rules) > 0 {
		p.Rules = c.Rules
	}
	if c.About != "" {
		p.About = c.About
	}
	for _, r := range p.Rules {
		for i := range r {
			if len(c.Body) > 0 && slices.Equal(r[i].On, []string{"REQUEST_BODY"}) {
				r[i].On = c.Body
			}
		}
	}
	return p, nil
}
