package syslog

// A syslog server for the tests.

import (
	"bufio"
	"io"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"
)

// server collects messages from a stream.
type server struct {
	net.Listener
	got   chan string
	conns chan net.Conn
}

func serve(t *testing.T, l net.Listener, format string) *server {
	t.Helper()
	s := &server{l, make(chan string, 1000), make(chan net.Conn, 100)}
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			s.conns <- c
			go s.read(bufio.NewReader(c), format)
		}
	}()
	return s
}

func (s *server) read(r *bufio.Reader, format string) {
	for {
		if format == JSON {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			s.got <- line
			continue
		}
		size, err := r.ReadString(' ')
		if err != nil {
			return
		}
		n, _ := strconv.Atoi(strings.TrimSpace(size))
		text := make([]byte, n)
		if _, err := io.ReadFull(r, text); err != nil {
			return
		}
		s.got <- string(text)
	}
}

func (s *server) port() int { return s.Addr().(*net.TCPAddr).Port }

func (s *server) next(t *testing.T, want string) {
	t.Helper()
	select {
	case got := <-s.got:
		if !strings.Contains(got, want) {
			t.Errorf("got %s, want %s", got, want)
		}
	case <-time.After(20 * time.Second):
		t.Fatalf("nothing arrived; want %s", want)
	}
}

func (s *server) quiet(t *testing.T) {
	t.Helper()
	select {
	case got := <-s.got:
		t.Errorf("unexpected: %s", got)
	case <-time.After(2500 * time.Millisecond): // two rounds
	}
}

func listen(t *testing.T, address string) net.Listener {
	t.Helper()
	l, err := net.Listen("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	return l
}
