package store

import (
	"strings"
	"testing"
)

func TestDatabaseURLs(t *testing.T) {
	for url, want := range map[string]string{
		"mysql://f12@db/f12":                      "must look like",
		"postgres://f12:hunter2@db/f12":           "contains a password",
		"postgres://f12@db/f12?password=hunter2":  "contains a password",
		"postgres://f12:hunter2@db:nonsense/f12":  "must look like",
		"postgres://f12@db/f12?sslmode=nonsense":  "sslmode",
		"postgres://f12@db/f12?sslrootcert=/none": "CA file",
	} {
		_, err := Postgres{URL: url}.check()
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", url, err)
		} else if strings.Contains(err.Error(), "hunter2") {
			t.Errorf("the message repeats the password: %v", err)
		}
	}
	c, err := Postgres{URL: "postgres://f12@db.example.com/f12"}.check()
	if err != nil {
		t.Fatal(err)
	}
	if c.TLSConfig == nil || c.TLSConfig.InsecureSkipVerify || c.TLSConfig.ServerName != "db.example.com" || len(c.Fallbacks) > 0 {
		t.Errorf("without sslmode the server is not checked: %+v, %d fallbacks", c.TLSConfig, len(c.Fallbacks))
	}
}
