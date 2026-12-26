package syslog

// The connection to the server.

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"net"
	"strconv"
	"sync"
	"time"
)

const patience = 10 * time.Second // for a connection, and for one message

var errClosed = errors.New("the server closed the connection")

// sender is one connection. Not for concurrent use.
type sender struct {
	Settings
	conn net.Conn

	mu     sync.Mutex
	broken error // what the other side let us know, which a write would only find out later
}

func dial(ctx context.Context, s Settings) (*sender, error) {
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	dialer := &net.Dialer{}
	if s.Protocol != UDP {
		dialer.Control = limitUnconfirmed
	}
	var conn net.Conn
	var err error
	switch s.Protocol {
	case TLS:
		config := &tls.Config{MinVersion: tls.VersionTLS12, ServerName: s.Host}
		if s.CAPEM != "" {
			config.RootCAs = x509.NewCertPool()
			config.RootCAs.AppendCertsFromPEM([]byte(s.CAPEM)) // check has read it already
		}
		conn, err = (&tls.Dialer{NetDialer: dialer, Config: config}).DialContext(ctx, "tcp", s.address())
	default:
		conn, err = dialer.DialContext(ctx, s.Protocol, s.address())
	}
	if err != nil {
		return nil, err
	}
	out := &sender{Settings: s, conn: conn}
	go out.listen()
	return out, nil
}

// listen notices a server that goes away, or a port on which nobody listens. Syslog servers say nothing else.
func (s *sender) listen() {
	buf := make([]byte, 512)
	for {
		if _, err := s.conn.Read(buf); err != nil {
			if errors.Is(err, io.EOF) {
				err = errClosed
			}
			s.mu.Lock()
			s.broken = err
			s.mu.Unlock()
			return
		}
	}
}

func (s *sender) problem() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.broken
}

func (s *sender) send(text []byte) error {
	if err := s.problem(); err != nil {
		return err
	}
	if err := s.conn.SetWriteDeadline(time.Now().Add(patience)); err != nil {
		return err
	}
	_, err := s.conn.Write(frame(s.Protocol, s.Format, text))
	return err
}

// frame separates messages within a stream: with their length (RFC 6587), or a line for each JSON object.
func frame(protocol, format string, text []byte) []byte {
	switch {
	case protocol == UDP:
		return text
	case format == JSON:
		return append(text, '\n')
	}
	return append([]byte(strconv.Itoa(len(text))+" "), text...)
}

func (s *sender) close() { _ = s.conn.Close() }

// try sends one message over a connection of its own. UDP only shows a problem if the server's system says so.
func try(ctx context.Context, s Settings, text []byte) error {
	out, err := dial(ctx, s)
	if err != nil {
		return err
	}
	defer out.close()
	if err := out.send(text); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(time.Second / 2):
	}
	return out.problem()
}
