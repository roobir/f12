package api

// User management. Administrators hand out temporary passwords made by F12 and never learn the
// password someone uses afterwards.

import (
	"errors"
	"net/http"
	"regexp"
	"slices"

	"github.com/google/uuid"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/store"
)

func (s *Server) userRoutes(mux *http.ServeMux) {
	s.read(mux, "GET /api/v1/users", auth.RoleAdmin, func(r *http.Request) (any, error) { return s.Store.Users(r.Context()) })
	s.change(mux, "POST /api/v1/users", auth.RoleAdmin, "added user", s.addUser)
	s.change(mux, "PUT /api/v1/users/{id}/role", auth.RoleAdmin, "changed role", s.setRole)
	s.change(mux, "POST /api/v1/users/{id}/password", auth.RoleAdmin, "reset password", s.resetPassword)
	s.change(mux, "DELETE /api/v1/users/{id}", auth.RoleAdmin, "deleted user", s.deleteUser)
}

// handover is the only answer that ever contains a password.
type handover struct {
	Name     string `json:"name"`
	Password string `json:"password"`
	Until    int64  `json:"until"`
}

// Names appear in the audit log, so they must not imitate each other or hide characters.
var validName = regexp.MustCompile(`^[a-z0-9][a-z0-9._@-]{0,63}$`)

func nameProblem(name string) error {
	if !validName.MatchString(name) {
		return httpError{http.StatusBadRequest, "use a user name of at most 64 letters a-z, digits, dots, dashes, underscores or @"}
	}
	return nil
}

func validRole(role string) error {
	if !slices.Contains([]string{auth.RoleAdmin, auth.RoleOperator, auth.RoleAuditor, auth.RoleReader}, role) {
		return httpError{http.StatusBadRequest, "the role must be admin, operator, auditor or reader"}
	}
	return nil
}

func (s *Server) addUser(r *http.Request) (string, any, error) {
	var in struct{ Name, Role string }
	if err := decode(r, &in); err != nil {
		return "", nil, err
	}
	name := userName(in.Name)
	if err := errors.Join(nameProblem(name), validRole(in.Role)); err != nil {
		return "", nil, err
	}
	password, hash, until := auth.Temporary()
	u := store.User{ID: uuid.NewString(), Name: name, Password: hash, Role: in.Role, View: currentUser(r).View, TemporaryUntil: until}
	if err := s.Store.CreateUser(r.Context(), u); errors.Is(err, store.ErrConflict) {
		return "", nil, httpError{http.StatusConflict, "there already is a user with this name"}
	} else if err != nil {
		return "", nil, err
	}
	return name + " as " + in.Role, handover{name, password, until}, nil
}

// otherUser finds the user in the path. Nobody changes their own account here: a slip would lock
// them out, and their password has its own page that asks for the current one.
func (s *Server) otherUser(r *http.Request) (*store.User, error) {
	id := r.PathValue("id")
	if id == currentUser(r).ID {
		return nil, httpError{http.StatusConflict, "another administrator has to change your account"}
	}
	return s.Store.User(r.Context(), id)
}

// passwordUser is otherUser for what makes no sense for people who sign in with a provider.
func (s *Server) passwordUser(r *http.Request) (*store.User, error) {
	u, err := s.otherUser(r)
	if err == nil && u.External {
		return nil, httpError{http.StatusConflict, "the sign-in provider decides on this account"}
	}
	return u, err
}

func (s *Server) setRole(r *http.Request) (string, any, error) {
	var in struct{ Role string }
	if err := decode(r, &in); err != nil {
		return "", nil, err
	}
	if err := validRole(in.Role); err != nil {
		return "", nil, err
	}
	u, err := s.passwordUser(r)
	if err != nil {
		return "", nil, err
	}
	return u.Name + " from " + u.Role + " to " + in.Role, nil, s.Store.SetRole(r.Context(), u.ID, in.Role)
}

func (s *Server) resetPassword(r *http.Request) (string, any, error) {
	u, err := s.passwordUser(r)
	if err != nil {
		return "", nil, err
	}
	password, hash, until := auth.Temporary()
	if err := s.Store.SetPassword(r.Context(), u.ID, hash, until); err != nil {
		return "", nil, err
	}
	s.attempts.Succeeded("name " + u.Name) // earlier failures were with the old password
	return u.Name, handover{u.Name, password, until}, nil
}

func (s *Server) deleteUser(r *http.Request) (string, any, error) {
	u, err := s.otherUser(r)
	if err != nil {
		return "", nil, err
	}
	return u.Name, nil, s.Store.DeleteUser(r.Context(), u.ID)
}
