package launcher

// The two private sockets between the launcher and f12: f12 reports readiness on one, and asks
// the launcher to act on the other. Both are only reachable by F12's own user.

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"time"
)

// Socket names in the run directory.
const (
	ReadySocket   = "ready.sock"
	ControlSocket = "launcher.sock"
)

// Status is what the GUI shows about versions and updates.
type Status struct {
	Image      string `json:"image"`
	Engine     string `json:"engine"`
	Running    string `json:"running"`
	FromImage  bool   `json:"fromImage"`
	OnTrial    bool   `json:"onTrial"`
	UpdatesOff string `json:"updatesOff,omitempty"`
	Alert      *Alert `json:"alert,omitempty"`
}

// Status describes the running binary.
func (l *Launcher) Status() Status {
	l.mu.Lock()
	defer l.mu.Unlock()
	return Status{Image: l.image.version.String(), Engine: l.opt.Install.Engine, Running: l.running.version.String(),
		FromImage: l.running.fromImage, OnTrial: l.onTrial, UpdatesOff: l.opt.UpdatesOff, Alert: l.state.Alert}
}

// Activate switches to an installed version and puts it on trial.
func (l *Launcher) Activate(version string) error {
	if l.opt.UpdatesOff != "" {
		return errors.New(l.opt.UpdatesOff)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.running.path == "" {
		return errors.New("F12 is still starting; try again in a moment")
	}
	next, err := l.verify(version)
	if err != nil {
		return err
	}
	if next.version.Compare(l.running.version) <= 0 {
		return errors.New("F12 " + version + " is not newer than the running version")
	}
	// The running version answered this request, so it works well enough to return to, even if
	// its own trial is not over yet. The trial then continues.
	if !l.running.fromImage {
		l.state.Previous = append(l.state.Previous, l.running.version.String())
	}
	delete(l.state.Quarantined, next.id()) // asking for it explicitly is a new chance
	delete(l.state.Starts, next.id())
	l.state.Alert = nil
	if err := l.save(); err != nil {
		return err
	}
	if err := l.point(version); err != nil {
		return err
	}
	select {
	case l.changed <- struct{}{}:
	default: // a switch is already pending and will pick this version up
	}
	return nil
}

// DismissAlert clears the notice about an undone update.
func (l *Launcher) DismissAlert() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.state.Alert = nil
	return l.save()
}

// Handler serves the control socket.
func (l *Launcher) Handler(restartEngine func() error) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /status", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(l.Status()) // the reader is gone if this fails
	})
	act := func(do func(*http.Request) error) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if err := do(r); err != nil {
				http.Error(w, err.Error(), http.StatusConflict)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		}
	}
	mux.Handle("POST /activate/{version}", act(func(r *http.Request) error { return l.Activate(r.PathValue("version")) }))
	mux.Handle("POST /dismiss-alert", act(func(*http.Request) error { return l.DismissAlert() }))
	mux.Handle("POST /restart-engine", act(func(*http.Request) error { return restartEngine() }))
	return mux
}

// Listen opens a socket that only this user can connect to.
func Listen(ctx context.Context, path string) (net.Listener, error) {
	_ = os.Remove(path) // left behind by a crash
	l, err := new(net.ListenConfig).Listen(ctx, "unix", path)
	if err != nil {
		return nil, err
	}
	return l, os.Chmod(path, 0o600)
}

func socketClient(path string) *http.Client {
	return &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{DisableKeepAlives: true,
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "unix", path)
		}}}
}
