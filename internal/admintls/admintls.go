// Package admintls serves the administration port. It only speaks HTTPS, but answers plain HTTP
// with a redirect, so that typing "host:8181" works and no password ever travels in the clear.
package admintls

import (
	"bufio"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"sync"
	"time"
)

const (
	firstByteWithin = 5 * time.Second
	tlsHandshake    = 0x16 // the first byte of every TLS connection
)

// Listener accepts TLS connections and redirects everything else.
type Listener struct {
	net.Listener
	config *tls.Config
	ready  chan net.Conn
	closed chan struct{}
	once   sync.Once
}

// New wraps l. certificate chooses what to present for a server name.
func New(l net.Listener, certificate func(*tls.ClientHelloInfo) (*tls.Certificate, error)) *Listener {
	out := &Listener{Listener: l, ready: make(chan net.Conn), closed: make(chan struct{}),
		config: &tls.Config{MinVersion: tls.VersionTLS12, NextProtos: []string{"h2", "http/1.1"}, GetCertificate: certificate}}
	go out.accept()
	return out
}

// Accept returns the next TLS connection.
func (l *Listener) Accept() (net.Conn, error) {
	select {
	case c := <-l.ready:
		return c, nil
	case <-l.closed:
		return nil, net.ErrClosed
	}
}

// Close stops accepting.
func (l *Listener) Close() error {
	l.once.Do(func() { close(l.closed) })
	return l.Listener.Close()
}

func (l *Listener) accept() {
	for {
		c, err := l.Listener.Accept()
		if errors.Is(err, net.ErrClosed) {
			return
		} else if err != nil {
			time.Sleep(50 * time.Millisecond) // for example out of file descriptors; it passes
			continue
		}
		go l.sort(c)
	}
}

func (l *Listener) sort(c net.Conn) {
	in := &peeked{Conn: c, reader: bufio.NewReader(c)}
	_ = c.SetReadDeadline(time.Now().Add(firstByteWithin))
	first, err := in.reader.Peek(1)
	if err != nil {
		c.Close()
		return
	}
	if first[0] != tlsHandshake {
		redirect(in)
		return
	}
	_ = c.SetReadDeadline(time.Time{})
	select {
	case l.ready <- tls.Server(in, l.config):
	case <-l.closed:
		c.Close()
	}
}

func redirect(c *peeked) {
	defer c.Close()
	r, err := http.ReadRequest(c.reader)
	if err != nil || r.Host == "" {
		return
	}
	_ = c.SetWriteDeadline(time.Now().Add(firstByteWithin))
	res := http.Response{StatusCode: http.StatusTemporaryRedirect, ProtoMajor: 1, ProtoMinor: 1, Close: true, Request: r,
		Header: http.Header{"Location": {"https://" + r.Host + r.URL.RequestURI()}}}
	_ = res.Write(c) // the browser tries again if this is lost
}

type peeked struct {
	net.Conn
	reader *bufio.Reader
}

func (p *peeked) Read(b []byte) (int, error) { return p.reader.Read(b) }
