package app

// The code with which a host joins, from the environment or a file.

import (
	"errors"
	"fmt"
	"os"
)

func (c Config) joinCode() (string, error) {
	switch {
	case c.JoinCode != "" && c.JoinCodeFile != "":
		return "", errors.New("set F12_JOIN_CODE or F12_JOIN_CODE_FILE, not both")
	case c.JoinCode != "":
		return c.JoinCode, nil
	case c.JoinCodeFile == "":
		return "", errors.New("this host has not joined yet: choose Add host on the control host and set F12_JOIN_CODE to the code")
	}
	raw, err := os.ReadFile(c.JoinCodeFile)
	if errors.Is(err, os.ErrPermission) {
		return "", fmt.Errorf("user ID %d cannot read the join code; change the owner or mode of the file: %w", os.Getuid(), err)
	}
	return string(raw), err
}
