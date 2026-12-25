package app

// Asking for the passphrase of a bundle.

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"
)

// passphrase never comes from an argument, where other users and the shell history could see it.
func (b *bundleCommand) passphrase(isNew bool) (string, error) {
	if b.passphraseFile != "" {
		text, err := os.ReadFile(b.passphraseFile)
		return strings.TrimRight(string(text), "\r\n"), err
	}
	if !term.IsTerminal(int(b.in.Fd())) {
		return "", errors.New("there is no terminal to ask for the passphrase; use -passphrase-file")
	}
	first, err := b.ask("Passphrase: ")
	if err != nil || !isNew {
		return first, err
	}
	second, err := b.ask("Again: ")
	if err == nil && first != second {
		err = errors.New("the two passphrases differ")
	}
	return first, err
}

func (b *bundleCommand) ask(prompt string) (string, error) {
	fmt.Fprint(os.Stderr, prompt)
	text, err := term.ReadPassword(int(b.in.Fd()))
	fmt.Fprintln(os.Stderr)
	return string(text), err
}
