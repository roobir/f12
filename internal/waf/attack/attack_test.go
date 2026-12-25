package attack

// Hiding secrets, and delivery while the other side is away.

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestSecretsAreHidden(t *testing.T) {
	for data, want := range map[string][2]string{
		"Matched Data: <script found within ARGS:q: <script>alert(1)</script>":           {"ARGS:q", "<script>alert(1)</script>"},
		"Matched Data: x found within ARGS:password: hunter2' or 1=1":                    {"ARGS:password", hidden},
		"Matched Data: x found within ARGS_POST:json.user.apiKey: abc":                   {"ARGS_POST:json.user.apiKey", hidden},
		"Matched Data: x found within REQUEST_COOKIES:sid: abc":                          {"REQUEST_COOKIES:sid", hidden},
		"Matched Data: x found within REQUEST_HEADERS:Authorization: Bearer abc":         {"REQUEST_HEADERS:Authorization", hidden},
		"Matched Data: x found within REQUEST_URI: /a?access_token=abc&q=1":              {"REQUEST_URI", "/a?access_token=" + hidden + "&q=1"},
		`Matched Data: x found within REQUEST_BODY: {"password":"a b c","q":"<script>"}`: {"REQUEST_BODY", `{"password":` + hidden + `,"q":"<script>"}`},
		"Matched Data: x found within REQUEST_HEADERS:X-Auth: abc":                       {"REQUEST_HEADERS:X-Auth", hidden},
		"Matched Data: x found within REQUEST_COOKIES: sid=abc":                          {"REQUEST_COOKIES", hidden},
		"Matched Data: x found within ARGS:password: a found within ARGS:q: b":           {"ARGS:password", hidden},
		"/login?pwd=hunter2": {"", "/login?pwd=" + hidden},
		"Matched Data: x found within ARGS:a\n: b\x1b[31m": {"ARGS:a·", "b·[31m"},
	} {
		target, value := matched(data)
		if target != want[0] || value != want[1] {
			t.Errorf("%q became %q and %q", data, target, value)
		}
	}
}

func TestLimitedCutsEverything(t *testing.T) {
	long := strings.Repeat("ä", 100_000)
	e := Event{Site: long, Request: long, Client: long, Host: long, Method: long, Path: long}
	for range 1000 {
		e.Rules = append(e.Rules, Rule{Message: long, Severity: long, Target: long, Value: long})
	}
	e = e.Limited()
	total := len(e.Site + e.Request + e.Client + e.Host + e.Method + e.Path)
	for _, r := range e.Rules {
		total += len(r.Message + r.Severity + r.Target + r.Value)
	}
	if total > 40_000 {
		t.Errorf("%d bytes are left", total)
	}
}

func TestBufferSurvivesFloodsAndOutages(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := &Buffer{}
		for i := range bufferSize + 7 {
			b.Take(Event{Client: fmt.Sprintf("192.0.%d.%d", i/250, i%250)})
		}
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		var working atomic.Bool
		got, dropped := 0, int64(0)
		go b.Run(ctx, func(_ context.Context, events []Event) error {
			if !working.Load() {
				return errors.New("away")
			}
			got += len(events)
			for _, e := range events {
				dropped += e.Dropped
			}
			return nil
		})
		time.Sleep(10 * time.Second)
		synctest.Wait()
		working.Store(true)
		time.Sleep(time.Minute)
		synctest.Wait()
		b.Take(Event{})
		time.Sleep(2 * time.Second)
		synctest.Wait()
		if got != bufferSize+1 || dropped != 7 {
			t.Errorf("%d events arrived and %d were counted", got, dropped)
		}
	})
}

func TestLineReconnects(t *testing.T) {
	socket := filepath.Join(t.TempDir(), "s")
	l := lineTo(socket)
	l.send(&Event{Site: "before F12 started"})
	for _, want := range []string{"before F12 started", "after a restart"} {
		ctx, cancel := context.WithCancel(t.Context())
		got, ended := make(chan Event, 1), make(chan error, 1)
		go func() { ended <- Listen(ctx, socket, func(e Event) { got <- e }) }()
		if e := <-got; e.Site != want {
			t.Errorf("got %q instead of %q", e.Site, want)
		}
		cancel()
		if err := <-ended; err != nil {
			t.Error(err)
		}
		time.Sleep(50 * time.Millisecond) // until the old connection is closed
		if want == "before F12 started" {
			l.send(&Event{Site: "after a restart"})
		}
	}
}

func TestOneVisitorCannotCrowdOutOthers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := &Buffer{}
		for i := range 1000 {
			b.Take(Event{Client: fmt.Sprintf("2001:db8::%x", i)}) // one network
		}
		b.Take(Event{Client: "192.0.2.1"})
		if n := len(b.events); n != perVisitor+1 || b.events[n-1].Dropped != 1000-perVisitor {
			t.Errorf("%d events kept, %d counted", n, b.events[n-1].Dropped)
		}
		time.Sleep(time.Minute)
		b.Take(Event{Client: "2001:db8::1"})
		if len(b.events) != perVisitor+2 {
			t.Error("a visitor is not reported again a minute later")
		}
	})
}
