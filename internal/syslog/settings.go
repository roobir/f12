// Package syslog sends events, attacks, administrative actions and requests of visitors to a syslog server
// or SIEM. It uses the same transports, formats and words as Radish and labber-pve. Nothing waits for it.
package syslog

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"errors"
	"net"
	"strconv"
	"strings"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/store"
)

// Transports and formats.
const (
	UDP = "udp"
	TCP = "tcp"
	TLS = "tls"

	RFC5424 = "rfc5424"
	JSON    = "json"
)

// Where the settings and the position are kept. They are no part of the draft, as they change no traffic.
const (
	settingsKey = "syslog/settings"
	positionKey = "syslog/position"
)

// Settings say where to send and what.
type Settings struct {
	Enabled  bool   `json:"enabled"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Protocol string `json:"protocol"`
	Format   string `json:"format"`
	CAPEM    string `json:"caPem,omitempty"` // replaces the public authorities for TLS
	Events   bool   `json:"events"`          // problems and news
	Attacks  bool   `json:"attacks"`
	Matches  bool   `json:"matches"` // with the text that a rule matched, which may be personal
	Audit    bool   `json:"audit"`
	Requests bool   `json:"requests"` // every request of a visitor
}

// WantsRequests reports whether the proxies have to report each request.
func (s Settings) WantsRequests() bool { return s.Enabled && s.Requests }

func (s Settings) address() string { return net.JoinHostPort(s.Host, strconv.Itoa(s.Port)) }

func defaults() Settings {
	return Settings{Port: 514, Protocol: UDP, Format: RFC5424, Events: true, Attacks: true, Audit: true}
}

// ErrSettings explains settings that cannot work.
type ErrSettings string

func (e ErrSettings) Error() string { return string(e) }

func (s *Settings) check() error {
	s.Host = strings.ToLower(strings.Trim(strings.TrimSpace(s.Host), "[]"))
	s.CAPEM = strings.TrimSpace(s.CAPEM)
	switch {
	case s.Protocol != UDP && s.Protocol != TCP && s.Protocol != TLS:
		return ErrSettings("the transport must be udp, tcp or tls")
	case s.Format != RFC5424 && s.Format != JSON:
		return ErrSettings("the format must be rfc5424 or json")
	case s.Port < 1 || s.Port > 65535:
		return ErrSettings("the port must be between 1 and 65535")
	case s.Host == "" && !s.Enabled:
		return nil
	case net.ParseIP(s.Host) == nil && !model.ValidHost(s.Host):
		return ErrSettings("enter the name or address of the server, without a port")
	case s.CAPEM != "" && !x509.NewCertPool().AppendCertsFromPEM([]byte(s.CAPEM)):
		return ErrSettings("the CA certificate is not readable; it starts with -----BEGIN CERTIFICATE-----")
	}
	return nil
}

// Load reads the settings.
func Load(ctx context.Context, st *store.Store) (Settings, error) {
	s := defaults()
	raw, err := st.Secret(ctx, settingsKey)
	if errors.Is(err, store.ErrNotFound) {
		return s, nil
	} else if err != nil {
		return s, err
	}
	return s, json.Unmarshal(raw, &s)
}

func save(ctx context.Context, st *store.Store, key string, v any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return st.SetSecret(ctx, key, raw)
}
