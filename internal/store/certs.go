package store

// Encrypted secrets and certificates. Private keys live only in the secrets table.

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"
)

// SetSecret encrypts and stores a value.
func (s *Store) SetSecret(ctx context.Context, name string, value []byte) error {
	return s.setSecret(ctx, s.db, name, value)
}

func (s *Store) setSecret(ctx context.Context, db execer, name string, value []byte) error {
	sealed, err := s.box.Seal(name, value)
	if err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, `INSERT INTO secrets (name, sealed, updated_at) VALUES (?, ?, ?)
		ON CONFLICT (name) DO UPDATE SET sealed = excluded.sealed, updated_at = excluded.updated_at`, name, sealed, time.Now().Unix())
	return err
}

// Secret returns a decrypted value or ErrNotFound.
func (s *Store) Secret(ctx context.Context, name string) ([]byte, error) {
	var sealed []byte
	if err := s.db.QueryRowContext(ctx, `SELECT sealed FROM secrets WHERE name = ?`, name).Scan(&sealed); err != nil {
		return nil, notFound(err)
	}
	return s.box.Open(name, sealed)
}

// DeleteSecret forgets a value. It is no error if there is none.
func (s *Store) DeleteSecret(ctx context.Context, name string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM secrets WHERE name = ?`, name)
	return err
}

// Certificate states and sources.
const (
	SourceACME   = "acme"
	SourceImport = "import"
	// SourceRequest is signed by an authority that F12 cannot talk to; see certs.Request.
	SourceRequest = "request"
	// SourceOwn is signed by F12's own authority, and SourceSelf only by its own key.
	SourceOwn  = "own"
	SourceSelf = "self"

	CertPending = "pending" // waiting for first issue
	CertReady   = "ready"
)

// Certificate is a managed or imported certificate; Chain is PEM, leaf first.
type Certificate struct {
	ID        string   `json:"id"`
	Names     []string `json:"names"`
	Source    string   `json:"source"` // see above
	Status    string   `json:"status"`
	NotAfter  int64    `json:"notAfter"`
	LastError string   `json:"lastError"`
	Failures  int      `json:"failures"`
	RetryAt   int64    `json:"retryAt"`
	Chain     string   `json:"-"`
	KeyKind   string   `json:"keyKind"` // what to order, as in certs.Kinds; empty: ECDSA P-256
	// Requested says that a request waits for the answer of an authority. Only reading fills it in.
	Requested bool `json:"requested"`
}

// KeySecret is the secret name of a certificate's private key.
func KeySecret(certID string) string { return "cert-key/" + certID }

// SaveIssued stores a certificate together with its key, so the two can never be out of step.
func (s *Store) SaveIssued(ctx context.Context, c Certificate, key []byte) error {
	return s.tx(ctx, func(tx *txn) error {
		if err := s.setSecret(ctx, tx, KeySecret(c.ID), key); err != nil {
			return err
		}
		return putCertificate(ctx, tx, c)
	})
}

// PutCertificate inserts or replaces a certificate row without touching its key.
func (s *Store) PutCertificate(ctx context.Context, c Certificate) error {
	return putCertificate(ctx, s.db, c)
}

type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func putCertificate(ctx context.Context, db execer, c Certificate) error {
	names, err := json.Marshal(c.Names)
	if err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, `INSERT INTO certificates (id, names, source, status, not_after, last_error, failures, retry_at, chain, key_kind, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT (id) DO UPDATE SET names = excluded.names, status = excluded.status,
		not_after = excluded.not_after, last_error = excluded.last_error, failures = excluded.failures, retry_at = excluded.retry_at, chain = excluded.chain`,
		c.ID, string(names), c.Source, c.Status, c.NotAfter, c.LastError, c.Failures, c.RetryAt, c.Chain, c.KeyKind, time.Now().Unix())
	return err
}

// Certificates lists all certificates, oldest first so the default certificate is stable.
func (s *Store) Certificates(ctx context.Context) ([]Certificate, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, names, source, status, not_after, last_error, failures, retry_at, chain, key_kind,
		EXISTS (SELECT 1 FROM secrets WHERE name = 'cert-request/' || certificates.id) FROM certificates ORDER BY created_at, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Certificate{}
	for rows.Next() {
		var c Certificate
		var names string
		if err := rows.Scan(&c.ID, &names, &c.Source, &c.Status, &c.NotAfter, &c.LastError, &c.Failures, &c.RetryAt, &c.Chain, &c.KeyKind, &c.Requested); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(names), &c.Names); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// DeleteCertificate removes a certificate and its key.
func (s *Store) DeleteCertificate(ctx context.Context, id string) error {
	return s.tx(ctx, func(tx *txn) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM secrets WHERE name IN (?, ?)`, KeySecret(id), requestSecret(id)); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `DELETE FROM certificates WHERE id = ?`, id)
		return affected(res, err, ErrNotFound)
	})
}
