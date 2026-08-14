package service

import (
	"fmt"
	"golang.org/x/term"
	"syscall"
	"os"
)


type PasswordEntry func(string, string) (string, error)


func TerminalPasswordEntry(description string, prompt string) (string, error) {
	fmt.Fprintf(os.Stderr, "%s %s", description, prompt)
	if password, err := term.ReadPassword(int(syscall.Stdin)); err != nil {
		return "", err
	} else {
		fmt.Fprintf(os.Stderr, "\n")
		return string(password), nil
	}
}
