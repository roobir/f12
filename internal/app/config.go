package app

import (
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
	"syscall"

	"github.com/roobir/f12/internal/base"
	"github.com/roobir/f12/internal/engine"
	"github.com/roobir/f12/internal/feed"
	"github.com/roobir/f12/internal/launcher"
	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/release"
	"github.com/roobir/f12/internal/secrets"
	"github.com/roobir/f12/internal/store"
)

// ModeVar selects what this container does; every image sets it.
const ModeVar = "F12_MODE"

// The modes.
const (
	ModeAIO     = "aio"           // everything in one container
	ModeControl = "control-plane" // settings and administration, no traffic
	ModeData    = "data-plane"    // traffic only, with settings from a control host
)

// rulesDir is where the image keeps the Core Rule Set for the first start.
const rulesDir = "/usr/local/share/f12/crs"

// Config is everything the environment can influence. All of it has a working default.
type Config struct {
	Mode         string
	DataDir      string
	RunDir       string
	Bind         string
	HTTPPort     int
	HTTPSPort    int
	HealthPort   int // where load balancers ask whether to send traffic
	AdminPort    int
	HostsPort    int    // where other hosts connect
	JoinDir      string // shared with the proxy container beside this one; see hosts.AdmitNeighbour
	JoinAddress  string // of this control host, for that container
	JoinCode     string // on a data-plane host
	JoinCodeFile string
	// ForgetSettings keeps the settings of a data-plane host in memory only.
	ForgetSettings bool
	SharedAddress  netip.Addr // which Keepalived gives to one of two hosts; only for display
	Key            secrets.KeySource
	Database       store.Postgres // without a URL, F12 uses SQLite in DataDir
	Name           string         // of this control host, for the others
	UpdateSource   string
	Launched       bool   // started by f12-launcher
	Image          string // version baked into the image, told by the launcher
	Engine         string
	Envoy          string // path to the binary
	BaseSocket     string // of the helper that updates the system, where there is one
	Rules          string // firewall rules in the image; the filter is off where they are missing
}

// FromEnv reads the configuration. The ports are fixed: Docker maps them to whatever is wanted.
func FromEnv() Config {
	env := func(name, otherwise string) string {
		if v := os.Getenv(name); v != "" {
			return v
		}
		return otherwise
	}
	data := env("F12_DATA", "/data")
	image, launched := os.LookupEnv(launcher.ImageVar)
	if !launched {
		image = release.Current
	}
	shared, err := netip.ParseAddr(os.Getenv("F12_SHARED_ADDRESS"))
	if err != nil && os.Getenv("F12_SHARED_ADDRESS") != "" {
		slog.Warn("F12_SHARED_ADDRESS is not an address, so the Hosts page does not show it")
	}
	name, _ := os.Hostname() // only for people
	return Config{Mode: env(ModeVar, ModeAIO), DataDir: data, RunDir: env("F12_RUN", "/run/f12"), Bind: env("F12_BIND", "0.0.0.0"),
		HTTPPort: 8080, HTTPSPort: 8443, HealthPort: 8183, AdminPort: 8181, HostsPort: link.Port,
		JoinDir: os.Getenv("F12_JOIN_DIR"), JoinAddress: env("F12_JOIN_ADDRESS", "control"),
		JoinCode: os.Getenv("F12_JOIN_CODE"), JoinCodeFile: os.Getenv("F12_JOIN_CODE_FILE"), ForgetSettings: os.Getenv("F12_KEEP_SETTINGS") == "false",
		SharedAddress: shared,
		Key: secrets.KeySource{Value: os.Getenv("F12_ENCRYPTION_KEY"), File: os.Getenv("F12_ENCRYPTION_KEY_FILE"),
			Generated: filepath.Join(data, "secrets.key")},
		Database: store.Postgres{URL: os.Getenv("F12_DATABASE_URL"), Password: databasePassword}, Name: env("F12_NAME", name),
		UpdateSource: env("F12_UPDATE_SOURCE", feed.Default), Launched: launched, Image: image, Engine: env(launcher.EngineVar, release.Engine), Envoy: env("F12_ENVOY", engine.DefaultBinary),
		Rules: env("F12_RULES", rulesDir), BaseSocket: env("F12_BASE_SOCKET", base.Socket)}
}

func (c Config) installation() (release.Installation, error) {
	image, err1 := release.ParseVersion(c.Image)
	running, err2 := release.ParseVersion(release.Current)
	return release.Installation{Image: image, Running: running, Engine: c.Engine, Platform: runtime.GOOS + "/" + runtime.GOARCH}, errors.Join(err1, err2)
}

// lock makes sure that only one F12 uses a data directory, for example while moving from the
// all-in-one container to separate ones.
func lock(path string) (unlock func(), err error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("the data directory is not writable by user ID %d: %w", os.Getuid(), err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return nil, errors.Join(fmt.Errorf("another F12 is using %s; stop it first", filepath.Dir(path)), f.Close())
	}
	return func() { f.Close() }, nil // closing releases the lock
}
