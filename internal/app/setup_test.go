package app

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/secrets"
	"github.com/roobir/f12/internal/store"
)

// Installers take the last "code=" in the log as the setup code, so nothing else may be called that.
func TestOnlyTheSetupCodeIsLoggedAsCode(t *testing.T) {
	var log bytes.Buffer
	before := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	defer slog.SetDefault(before)
	box, err := secrets.New([]byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(t.Context(), t.TempDir(), box)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	setup, err := Config{RunDir: t.TempDir()}.firstRunToken(t.Context(), st)
	if err != nil {
		t.Fatal(err)
	}
	st.AddNews(t.Context(), store.Incident{Code: "F12_STARTED", Name: "0.1.2", Message: "F12 0.1.2 started."})
	if strings.Count(log.String(), "code=") != 1 || !strings.Contains(log.String(), "code="+setup.Token) {
		t.Errorf("the log has another code:\n%s", log.String())
	}
}

func TestSetupCode(t *testing.T) {
	c := Config{RunDir: t.TempDir()}
	short, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel()
	if err := SetupCode(short, c, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "is F12 running") {
		t.Errorf("without F12: %v", err)
	}
	box, err := secrets.New([]byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(t.Context(), t.TempDir(), box)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	setup, err := c.firstRunToken(t.Context(), st)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := SetupCode(t.Context(), c, &out); err != nil || strings.TrimSpace(out.String()) != setup.Token {
		t.Errorf("%q, %v", out.String(), err)
	}
	setup.Done()
	if err := SetupCode(t.Context(), c, &out); err == nil || !strings.Contains(err.Error(), "already set up") {
		t.Errorf("after the setup: %v", err)
	}
}
