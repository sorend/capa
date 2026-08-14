package service

import (
	"fmt"
	"os"

	"golang.org/x/term"
)

type PasswordEntry func(string, string) (string, error)

func TerminalPasswordEntry(description string, prompt string) (string, error) {
	fmt.Fprintf(os.Stderr, "%s %s", description, prompt)
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	if err != nil {
		return "", err
	}
	fmt.Fprintln(os.Stderr)
	return string(password), nil
}
