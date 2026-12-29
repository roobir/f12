package base

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Helper runs as root. It does one job at a time.
type Helper struct {
	Dir string // where it remembers what it knows
	// Run starts a program and passes on its output, and what it writes to its fourth file, line by line.
	Run     func(ctx context.Context, args []string, output, status func(line string)) error
	Proc    string // /proc
	Release string // /etc/os-release
	Root    string // where to look for signs of a container and of harden.sh; empty for /

	mu   sync.Mutex
	know Status
	jobs sync.WaitGroup
}

var errBusy = errors.New("another job is still running")

const stateFile = "state.json"

// Serve answers until ctx ends, and then waits for a job: an update that is cut off can leave a broken system.
func (h *Helper) Serve(ctx context.Context, l net.Listener) error {
	h.load()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /status", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(h.status()) // F12 asks again if it is lost
	})
	mux.HandleFunc("POST /{command}", func(w http.ResponseWriter, r *http.Request) {
		if err := h.do(r.PathValue("command")); err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	s := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	stop := context.AfterFunc(ctx, func() { _ = s.Close() })
	defer stop()
	err := s.Serve(l)
	h.jobs.Wait()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func (h *Helper) do(command string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if command == AutomaticOn || command == AutomaticOff {
		h.know.Automatic = command == AutomaticOn
		return h.save()
	}
	steps, known := map[string]func(*job) error{Check: h.check, Update: h.update, Restart: h.restart, nightly: h.nightly}[command]
	if !known {
		return errors.New("this helper does not know that command")
	}
	if h.know.Job.Running() {
		return errBusy
	}
	h.know.Job = &Job{Command: command, Started: time.Now().Unix(), Log: []string{}}
	h.jobs.Go(func() {
		ctx, cancel := context.WithTimeout(context.Background(), within)
		defer cancel()
		err := steps(&job{h, ctx})
		h.mu.Lock()
		defer h.mu.Unlock()
		j := h.know.Job
		if j.Ended, j.Doing, j.Percent = time.Now().Unix(), "", 100; err != nil {
			j.Problem = err.Error()
			slog.Error("a job for the system failed", "job", command, "err", err)
		} else {
			slog.Info("a job for the system is done", "job", command)
		}
		if err := h.save(); err != nil {
			slog.Error("remember the state of the system", "err", err)
		}
	})
	return nil
}

// status copies what is known, because a job may be changing it.
func (h *Helper) status() Status {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := h.know
	out.System, out.Stale = systemName(h.Release), stale(h.Proc)
	out.Loose = h.loose()
	if h.know.Job != nil {
		j := *h.know.Job
		j.Log = append([]string{}, j.Log...)
		out.Job = &j
	}
	return out
}

// loose looks for the file that systemd makes in containers, and the one that harden.sh leaves.
func (h *Helper) loose() bool {
	kind, err := os.ReadFile(filepath.Join(h.Root, "/run/systemd/container"))
	if err != nil || strings.TrimSpace(string(kind)) == "" {
		return false
	}
	_, err = os.Stat(filepath.Join(h.Root, "/etc/apt/apt.conf.d/90f12"))
	return errors.Is(err, os.ErrNotExist)
}

func (h *Helper) load() {
	h.know.Packages = []Package{}
	raw, err := os.ReadFile(filepath.Join(h.Dir, stateFile))
	if err == nil {
		err = json.Unmarshal(raw, &h.know)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		slog.Warn("start without what was known about the system", "err", err)
	}
	if j := h.know.Job; j.Running() {
		j.Ended, j.Problem = time.Now().Unix(), "this machine stopped before the job was done"
	}
}

// save keeps the state for after a restart. The caller holds h.mu.
func (h *Helper) save() error {
	raw, err := json.Marshal(h.know)
	if err != nil {
		return err
	}
	next := filepath.Join(h.Dir, stateFile+".new")
	if err := os.WriteFile(next, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(next, filepath.Join(h.Dir, stateFile))
}

func systemName(release string) string {
	raw, err := os.ReadFile(release)
	if err != nil {
		return "Linux"
	}
	for line := range strings.Lines(string(raw)) {
		if name, ok := strings.CutPrefix(strings.TrimSpace(line), "PRETTY_NAME="); ok {
			return strings.Trim(name, `"`)
		}
	}
	return "Linux"
}
