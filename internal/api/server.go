// Package api is F12's administration interface: a JSON API with server-sent events, and the
// embedded web interface. Every route states the role it needs; every change is audited.
package api

import (
	"context"
	"io/fs"
	"net/http"

	"github.com/roobir/f12/internal/acme"
	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/control"
	"github.com/roobir/f12/internal/crowdsec"
	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/launcher"
	"github.com/roobir/f12/internal/live"
	"github.com/roobir/f12/internal/rules"
	"github.com/roobir/f12/internal/standby"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/update"
	"github.com/roobir/f12/internal/watch"
)

// Server holds what the handlers need.
type Server struct {
	Store   *store.Store
	Control *control.Controller
	ACME    *acme.Manager
	Live    *live.Hub
	Updater *update.Updater
	// Launcher is nil when F12 runs without one, as in development.
	Launcher *launcher.Client
	// UpdatesOff explains why this installation is not updated from the interface; empty allows it.
	UpdatesOff string
	Setup      *Setup
	Web        fs.FS // the built interface
	Hosts      *hosts.Service
	Rules      *rules.Service
	CrowdSec   *crowdsec.Service
	Watch      *watch.Service
	Envoy      string // path to the binary, which also checks scripts
	RunDir     string // for short-lived files
	// LocalEngine says that this host carries traffic itself. EngineUp then speaks for it, and
	// otherwise for the other hosts together.
	LocalEngine bool
	EngineUp    func(context.Context) bool
	Machine     standby.Host // where this process runs
	attempts    *auth.Limiter
}

type userKey struct{}

func currentUser(r *http.Request) *store.User {
	u, _ := r.Context().Value(userKey{}).(*store.User)
	return u
}

// Handler returns the complete interface.
func (s *Server) Handler() http.Handler {
	s.attempts = auth.NewLimiter()
	mux := http.NewServeMux()
	s.publicRoutes(mux)
	s.configRoutes(mux)
	s.certificateRoutes(mux)
	s.requestRoutes(mux)
	s.systemRoutes(mux)
	s.userRoutes(mux)
	s.secondFactorRoutes(mux)
	s.hostRoutes(mux)
	s.bundleRoutes(mux)
	s.attackRoutes(mux)
	s.ruleRoutes(mux)
	s.identityRoutes(mux)
	s.adminSignInRoutes(mux)
	s.healthRoutes(mux)
	s.scriptRoutes(mux)
	s.crowdSecRoutes(mux)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		fail(w, httpError{http.StatusNotFound, "no such endpoint"})
	})
	mux.Handle("/", webHandler(s.Web))
	// Browsers say where a request comes from; anything cross-site that could change state is refused.
	return secureHeaders(http.NewCrossOriginProtection().Handler(mux))
}

// read registers a handler that returns JSON to users with at least the given role.
func (s *Server) read(mux *http.ServeMux, pattern, role string, do func(*http.Request) (any, error)) {
	mux.Handle(pattern, s.signedIn(role, func(w http.ResponseWriter, r *http.Request) {
		v, err := do(r)
		if err != nil {
			fail(w, err)
			return
		}
		reply(w, v)
	}))
}

// change is like read for actions that alter something. The handler returns what it acted on;
// the audit entry is written before the caller hears of success.
func (s *Server) change(mux *http.ServeMux, pattern, role, action string, do func(*http.Request) (target string, result any, err error)) {
	mux.Handle(pattern, s.signedIn(role, func(w http.ResponseWriter, r *http.Request) {
		target, v, err := do(r)
		if err != nil {
			fail(w, err)
			return
		}
		if err := s.Store.Audit(context.WithoutCancel(r.Context()), currentUser(r).Name, clientIP(r), action, target); err != nil {
			fail(w, err)
			return
		}
		reply(w, v)
	}))
}

// beforeOwnPassword lists all that works with a temporary password, apart from signing out.
var beforeOwnPassword = map[string]bool{"GET /api/v1/me": true, "PUT /api/v1/me/password": true}

func (s *Server) signedIn(role string, next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, err := s.sessionUser(r)
		if err != nil {
			fail(w, err)
			return
		}
		if u.TemporaryUntil > 0 && !beforeOwnPassword[r.Pattern] {
			fail(w, httpError{http.StatusForbidden, "choose your own password first"})
			return
		}
		if !auth.Allows(u.Role, role) {
			fail(w, httpError{http.StatusForbidden, "your role does not allow this"})
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), userKey{}, u)))
	})
}

func secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		// No HSTS: with a self-signed certificate it would lock the administrator out for good.
		next.ServeHTTP(w, r)
	})
}
