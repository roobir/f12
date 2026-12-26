package bundle

import (
	"strings"
	"testing"

	"github.com/roobir/f12/internal/authority"
	"github.com/roobir/f12/internal/certs"
	"github.com/roobir/f12/internal/store"
)

func TestTheOwnAuthorityMovesAlong(t *testing.T) {
	from, to, lab, other := original(t), newSide(t), newSide(t), newSide(t)
	ctx := t.Context()
	own := authority.NewService(from.st, nil)
	if _, err := own.Create(ctx, "", []string{"home.example"}); err != nil {
		t.Fatal(err)
	}
	if _, err := own.Order(ctx, certs.ECDSA384, []string{"*.home.example"}); err != nil {
		t.Fatal(err)
	}
	from.certificate(t, store.SourceSelf, "*.self.example")
	if notes, err := to.load(t, from, Options{}); err != nil || len(notes) > 0 {
		t.Fatalf("%v %v", notes, err)
	}
	if asJSON(t, from.content(t)) != asJSON(t, to.content(t)) {
		t.Error("the copy differs")
	}
	if notes, err := lab.load(t, from, Options{Lab: true}); err != nil || !strings.Contains(strings.Join(notes, " "), "own authority") {
		t.Errorf("%v %v", notes, err)
	}
	if _, err := authority.NewService(other.st, nil).Create(ctx, "", []string{"home.example"}); err != nil {
		t.Fatal(err)
	}
	if notes, err := other.load(t, from, Options{}); err != nil || len(notes) != 1 {
		t.Errorf("%v %v", notes, err)
	}
	for name, s := range map[string]side{"lab": lab, "other": other} {
		if got := s.content(t); got.Authority == from.content(t).Authority || source(got, "*.home.example") != store.SourceImport {
			t.Errorf("%s: the certificate came as %s", name, source(got, "*.home.example"))
		}
	}
}

func source(b *Bundle, name string) string {
	for _, c := range b.Certificates {
		if c.Names[0] == name {
			return c.Source
		}
	}
	return "missing"
}
