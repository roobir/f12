package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

// movedFile is the note beside a database that is no longer in use.
const movedFile = "moved-to-postgresql.json"

type movedNote struct {
	To string    `json:"to"`
	At time.Time `json:"at"`
}

// CheckMoved refuses a database that has moved to PostgreSQL.
func CheckMoved(dir string) error {
	path := filepath.Join(dir, movedFile)
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	var n movedNote
	if err := json.Unmarshal(raw, &n); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return fmt.Errorf("this installation moved to %s on %s: set F12_DATABASE_URL. To go back to the old settings, delete %s",
		n.To, n.At.Format(time.DateTime), path)
}

func leaveNote(dir, target string) error {
	u, err := url.Parse(target)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(movedNote{To: u.Host + u.Path, At: time.Now().UTC().Truncate(time.Second)})
	if err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(dir, movedFile), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(raw)
	if err := errors.Join(err, f.Sync(), f.Close()); err != nil {
		return err
	}
	d, err := os.Open(dir) // so that the name survives a power cut as well
	if err != nil {
		return err
	}
	return errors.Join(d.Sync(), d.Close())
}
