package script

// Texts that must stay texts in the program for Envoy.

import (
	"strings"
	"testing"
)

func TestSourcesStayText(t *testing.T) {
	got := Join([]Source{{Name: `a"b`, Text: "x = \"1\\\"\n end os.exit() é", Refuse: true}, {Name: "two"}})
	want := "\nadd(\"a\\034b\", true, \"x = \\0341\\092\\034\\010 end os.exit() \\195\\169\")\nadd(\"two\", false, \"\")"
	if !strings.HasSuffix(got, want) {
		t.Errorf("%s", got[len(got)-len(want):])
	}
}
