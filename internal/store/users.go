package store

// The people who may administer F12.

import (
	"context"
	"errors"
	"time"
)

// RoleAdmin is the role that manages users; at least one user always has it.
const RoleAdmin = "admin"

// ErrLastAdmin protects against locking everyone out.
var ErrLastAdmin = errors.New("this is the last administrator; make someone else administrator first")

// User is a person who signs in. Password is an Argon2id hash.
type User struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Password string `json:"-"`
	Role     string `json:"role"`
	View     string `json:"view"` // quick or enterprise
	// TemporaryUntil is when a password that someone else handed out stops working, or 0 once
	// the user has chosen one.
	TemporaryUntil int64 `json:"temporaryUntil"`
	SecondFactor   bool  `json:"secondFactor"` // signing in takes a one-time code
	CreatedAt      int64 `json:"createdAt"`
	LastSignIn     int64 `json:"lastSignIn"` // 0: never
	// External says that this person signs in with a provider, which also decides on the role.
	External bool `json:"external"`
	identity string
}

// HasUsers reports whether first-run setup is complete.
func (s *Store) HasUsers(ctx context.Context) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM users`).Scan(&n)
	return n > 0, err
}

// CreateFirstUser adds the first administrator and fails if any user exists.
func (s *Store) CreateFirstUser(ctx context.Context, u User) error {
	res, err := s.db.ExecContext(ctx, `INSERT INTO users (id, name, password, role, view, created_at)
		SELECT ?, ?, ?, ?, ?, ? WHERE NOT EXISTS (SELECT 1 FROM users)`, u.ID, u.Name, u.Password, u.Role, u.View, time.Now().Unix())
	return affected(res, err, ErrConflict)
}

// CreateUser adds a user and returns ErrConflict if the name is taken.
func (s *Store) CreateUser(ctx context.Context, u User) error {
	res, err := s.db.ExecContext(ctx, `INSERT INTO users (id, name, password, role, view, temporary_until, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?) ON CONFLICT (name) DO NOTHING`, u.ID, u.Name, u.Password, u.Role, u.View, u.TemporaryUntil, time.Now().Unix())
	return affected(res, err, ErrConflict)
}

const userColumns = `u.id, u.name, u.password, u.role, u.view, u.temporary_until, u.second_factor, u.created_at, u.last_sign_in, u.identity`

func scanUser(row interface{ Scan(...any) error }) (*User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Name, &u.Password, &u.Role, &u.View, &u.TemporaryUntil, &u.SecondFactor, &u.CreatedAt, &u.LastSignIn, &u.identity)
	u.External = u.identity != ""
	return &u, notFound(err)
}

// Users lists everyone by name.
func (s *Store) Users(ctx context.Context) ([]User, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+userColumns+` FROM users u ORDER BY u.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []User{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *u)
	}
	return out, rows.Err()
}

// User finds a user by ID.
func (s *Store) User(ctx context.Context, id string) (*User, error) {
	return scanUser(s.db.QueryRowContext(ctx, `SELECT `+userColumns+` FROM users u WHERE u.id = ?`, id))
}

// UserByName finds a user for sign-in.
func (s *Store) UserByName(ctx context.Context, name string) (*User, error) {
	return scanUser(s.db.QueryRowContext(ctx, `SELECT `+userColumns+` FROM users u WHERE u.name = ?`, name))
}

// SetView remembers whether the user works in Quick or Enterprise mode.
func (s *Store) SetView(ctx context.Context, userID, view string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE users SET view = ? WHERE id = ?`, view, userID)
	return err
}

// SetRole changes what a user may do, effective at once for open sessions too.
func (s *Store) SetRole(ctx context.Context, userID, role string) error {
	return s.tx(ctx, func(tx *txn) error {
		if role != RoleAdmin {
			if err := othersAdminister(ctx, tx, userID); err != nil {
				return err
			}
		}
		res, err := tx.ExecContext(ctx, `UPDATE users SET role = ? WHERE id = ?`, role, userID)
		return affected(res, err, ErrNotFound)
	})
}

// DeleteUser removes a user and ends their sessions. Their audit entries stay.
func (s *Store) DeleteUser(ctx context.Context, userID string) error {
	return s.tx(ctx, func(tx *txn) error {
		if err := othersAdminister(ctx, tx, userID); err != nil {
			return err
		}
		if err := forgetCodes(ctx, tx, userID); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, userID)
		return affected(res, err, ErrNotFound)
	})
}

// othersAdminister fails if F12 would have no administrator with a password without this user. One who
// needs a provider does not count: it can be away, or be set up wrongly. It runs in the transaction of the change, so two administrators cannot remove each other at the same moment.
func othersAdminister(ctx context.Context, tx *txn, userID string) error {
	var others int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM users WHERE role = ? AND id <> ? AND identity = ''`, RoleAdmin, userID).Scan(&others); err != nil {
		return err
	}
	if others == 0 {
		return ErrLastAdmin
	}
	return nil
}

// SetPassword replaces the password hash and signs the user out everywhere. temporaryUntil is 0
// for a password the user chose.
func (s *Store) SetPassword(ctx context.Context, userID, hash string, temporaryUntil int64) error {
	return s.tx(ctx, func(tx *txn) error {
		res, err := tx.ExecContext(ctx, `UPDATE users SET password = ?, temporary_until = ? WHERE id = ?`, hash, temporaryUntil, userID)
		if err := affected(res, err, ErrNotFound); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ?`, userID)
		return err
	})
}
