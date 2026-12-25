package hosts

// Letting new hosts in.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/pki"
	"github.com/roobir/f12/internal/store"
)

// CodeWorksFor is how long a join code can be used unless someone chooses otherwise.
const CodeWorksFor = 15 * time.Minute

// ErrInvalid marks invitations that cannot work, with a message for the administrator.
var ErrInvalid = errors.New("invalid host")

var nameRE = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]{0,62}$`)

// Invitation says which host may join.
type Invitation struct {
	Name, Group string
	Address     string // of the control host, as the new host reaches it; the port is optional
	WorksFor    time.Duration
}

func (i *Invitation) check() error {
	if !nameRE.MatchString(i.Name) {
		return fmt.Errorf("%w: use a name of at most 63 letters a-z, digits, dots and dashes", ErrInvalid)
	}
	if !model.ValidGroup(i.Group) {
		return fmt.Errorf("%w: use a group name of at most 32 letters a-z, digits and dashes", ErrInvalid)
	}
	host, port, err := net.SplitHostPort(i.Address)
	if err != nil { // no port
		host, port = strings.Trim(i.Address, "[]"), strconv.Itoa(link.Port)
	}
	n, err := strconv.ParseUint(port, 10, 16)
	if err != nil || n == 0 || (net.ParseIP(host) == nil && !model.ValidHost(host)) {
		return fmt.Errorf("%w: use an address such as 192.168.1.10:%d or f12.example.com", ErrInvalid, link.Port)
	}
	i.Address = net.JoinHostPort(host, port)
	return nil
}

// Invite creates the code with which one host can join. It also works beside a running F12.
func Invite(ctx context.Context, st *store.Store, i Invitation) (code string, until time.Time, err error) {
	return invite(ctx, st, i, false)
}

func invite(ctx context.Context, st *store.Store, i Invitation, automatic bool) (code string, until time.Time, err error) {
	if err := i.check(); err != nil {
		return "", until, err
	}
	root, err := authority(ctx, st)
	if err != nil {
		return "", until, err
	}
	secret := auth.Token()
	until = time.Now().Add(i.WorksFor)
	err = st.PutJoinCode(ctx, store.JoinCode{Name: i.Name, Group: i.Group, Hash: auth.TokenHash(secret), Automatic: automatic, ExpiresAt: until.Unix()})
	if errors.Is(err, store.ErrConflict) {
		return "", until, fmt.Errorf("%w: there already is a host with this name; remove it first or choose another one", ErrInvalid)
	}
	return link.Code{Address: i.Address, Fingerprint: pki.Fingerprint(root.Cert), Secret: secret}.String(), until, err
}

// join answers a host that has a code but no certificate yet.
func (s *Service) join(w http.ResponseWriter, r *http.Request) {
	var in link.JoinRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequest)).Decode(&in); err != nil {
		http.Error(w, "unreadable request", http.StatusBadRequest)
		return
	}
	hash := auth.TokenHash(in.Secret)
	if err := s.store.CodeWorks(r.Context(), hash); err != nil {
		refuse(w, r, err)
		return
	}
	h := &store.Host{ID: uuid.NewString(), Version: clip(in.Version, 64), Engine: clip(in.Engine, 64)}
	cert, err := s.root.Host(h.ID, in.Request) // before the code is used up
	if err != nil {
		http.Error(w, "unusable certificate request", http.StatusBadRequest)
		return
	}
	if err := s.store.Join(r.Context(), hash, h); err != nil {
		refuse(w, r, err)
		return
	}
	ctx := context.WithoutCancel(r.Context()) // the host is in now, even if it hangs up
	if err := s.store.Audit(ctx, h.Name, clientIP(r), "joined as host", "group "+h.Group); err != nil {
		slog.Error("record a new host", "host", h.Name, "err", err)
	}
	news(ctx, s.store, HostJoined, h.ID, h.Name, h.Name+" joined from "+clientIP(r)+" in group "+h.Group+".")
	answer(w, link.Certificate{Certificate: pki.EncodeCert(cert), Authority: pki.EncodeCert(s.root.Cert)})
	go s.Joined(ctx)
}

func refuse(w http.ResponseWriter, r *http.Request, err error) {
	if !errors.Is(err, store.ErrNotFound) && !errors.Is(err, store.ErrConflict) {
		failed(w, "add a host", err)
		return
	}
	slog.Warn("a host tried to join with a code that does not work", "client", clientIP(r))
	http.Error(w, "this join code is wrong, used or expired; create a new one on the hosts page", http.StatusForbidden)
}

func (s *Service) renew(w http.ResponseWriter, r *http.Request, h *store.Host) {
	var in link.RenewRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequest)).Decode(&in); err != nil {
		http.Error(w, "unreadable request", http.StatusBadRequest)
		return
	}
	cert, err := s.root.Host(h.ID, in.Request)
	if err != nil {
		http.Error(w, "unusable certificate request", http.StatusBadRequest)
		return
	}
	answer(w, link.Certificate{Certificate: pki.EncodeCert(cert), Authority: pki.EncodeCert(s.root.Cert)})
}
