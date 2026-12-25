package api

// Somebody comes back from the sign-in provider: who it is, and what they may do.

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

// enter signs the person in who came back, or returns the reason why not.
func (s *Server) enter(w http.ResponseWriter, r *http.Request) (reason string) {
	ctx := r.Context()
	key := "ip " + clientIP(r)
	if err := s.attempt(key); err != nil {
		return reasonWait
	}
	refuse := func(name, reason string, why error) string {
		s.attempts.Failed(key)
		slog.Warn("sign-in with the provider failed", "client", clientIP(r), "err", why)
		if err := s.Store.Audit(context.WithoutCancel(ctx), name, clientIP(r), "failed to sign in", why.Error()); err != nil {
			slog.Error("could not write the audit log", "err", err)
		}
		return reason
	}
	const nobody = "(not known)"
	flow, err := flowOf(r)
	if err != nil {
		return refuse(nobody, reasonFailed, err)
	}
	a, l, err := s.login(ctx)
	if err != nil {
		return refuse(nobody, reasonFailed, err)
	}
	q := r.URL.Query()
	if refused := q.Get("error"); refused != "" {
		return refuse(nobody, reasonFailed, errors.New("the provider answered "+readable(refused)))
	}
	who, err := l.Finish(ctx, flow, q.Get("state"), q.Get("code"))
	if err != nil {
		return refuse(nobody, reasonFailed, err)
	}
	names := accountNames(who.Name, who.Issuer)
	role := roleOf(a.Roles, who.Groups)
	if role == "" {
		return refuse(names[0], reasonGroups, errors.New("in none of the groups that may use F12"))
	}
	u, err := s.Store.ExternalUser(ctx, who.Issuer, who.Subject, role, names...)
	if err != nil {
		return refuse(names[0], reasonName, err)
	}
	if err := s.welcome(w, r, u, "with "+a.Provider.Name+" as "+role); err != nil {
		return refuse(u.Name, reasonFailed, err)
	}
	s.attempts.Succeeded(key)
	return ""
}

var (
	unusual    = regexp.MustCompile(`[^a-z0-9._@-]+`)
	unreadable = regexp.MustCompile(`[^a-z_]+`)
)

// readable shortens an error code, which anybody can put into the address.
func readable(code string) string {
	code = unreadable.ReplaceAllString(code, "")
	return code[:min(len(code), 64)]
}

// accountNames returns names for a new account: the usual one, and one that is free if somebody with a
// password already has it. They follow the same rules as other names.
func accountNames(name, issuer string) []string {
	name = strings.TrimLeft(unusual.ReplaceAllString(userName(name), "-"), "._@-")
	if name == "" {
		name = "user"
	}
	at := ""
	if u, err := url.Parse(issuer); err == nil {
		at = "@" + unusual.ReplaceAllString(strings.ToLower(u.Hostname()), "-")
	}
	const longest = 64
	at = at[:min(len(at), longest/2)]
	return []string{name[:min(len(name), longest)], name[:min(len(name), longest-len(at))] + at}
}
