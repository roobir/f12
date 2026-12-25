package rulepack

// Files that somebody made to do harm.

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"strings"
	"testing"
)

// pack writes an archive as an attacker might.
func pack(t *testing.T, entries ...tar.Header) []byte {
	t.Helper()
	var out bytes.Buffer
	z := gzip.NewWriter(&out)
	w := tar.NewWriter(z)
	for _, h := range entries {
		body := h.Linkname
		if h.Typeflag == 0 {
			h.Typeflag, h.Linkname, h.Size = tar.TypeReg, "", int64(len(body))
		} else {
			body = ""
		}
		if err := w.WriteHeader(&h); err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(body))
	}
	if err := errors.Join(w.Close(), z.Close()); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestHostileArchives(t *testing.T) {
	manifest := func(files string) tar.Header {
		return tar.Header{Name: "manifest.json", Linkname: `{"product":"f12-rules","version":"4.26.0","files":{` + files + `}}`}
	}
	rule := tar.Header{Name: "rules/A.conf", Linkname: "x"}
	listed := `"A.conf":"` + sum([]byte("x")) + `"`
	if _, err := Read(pack(t, manifest(listed), rule)); err != nil {
		t.Fatalf("the harmless one: %v", err)
	}
	for what, archive := range map[string][]byte{
		"empty":               {},
		"no manifest":         pack(t, rule),
		"no rules":            pack(t, manifest("")),
		"changed rule":        pack(t, manifest(listed), tar.Header{Name: "rules/A.conf", Linkname: "y"}),
		"missing rule":        pack(t, manifest(listed+`,"B.conf":"00"`), rule),
		"extra rule":          pack(t, manifest(listed), rule, tar.Header{Name: "rules/B.conf", Linkname: "x"}),
		"path outside":        pack(t, manifest(listed), rule, tar.Header{Name: "rules/../../x.conf", Linkname: "x"}),
		"other file":          pack(t, manifest(listed), rule, tar.Header{Name: "run.sh", Linkname: "x"}),
		"link":                pack(t, manifest(listed), tar.Header{Name: "rules/A.conf", Linkname: "/etc/passwd", Typeflag: tar.TypeSymlink}),
		"too large":           pack(t, manifest(listed), tar.Header{Name: "rules/A.conf", Linkname: strings.Repeat("x", maxContent)}),
		"version with a path": pack(t, tar.Header{Name: "manifest.json", Linkname: `{"product":"f12-rules","version":"../x","files":{` + listed + `}}`}, rule),
	} {
		if _, err := Read(archive); !errors.Is(err, ErrUnreadable) {
			t.Errorf("%s: %v", what, err)
		}
	}
}
