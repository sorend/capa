package service

import (
	"errors"
	"fmt"
	"os/exec"
	"path"
	"strings"

	"github.com/gosimple/slug"
)

type PassStore struct {
	PassCommand string
	Prefix      string
}

// Run "pass" command with the password on stdin
func runPass(passCommand string, password string, arg ...string) error {
	cmd := exec.Command(passCommand, arg...)
	cmd.Stdin = strings.NewReader(password + "\n")
	output, err := cmd.CombinedOutput()
	if err != nil {
		var exitErr *exec.ExitError
		msg := strings.TrimSpace(string(output))
		if errors.As(err, &exitErr) && msg != "" {
			return fmt.Errorf("pass %s failed: %s", arg, msg)
		}
		return fmt.Errorf("pass %s: %w", arg, err)
	}
	return nil
}

func slugify(component string) string {
	if s := slug.Make(component); s != "" {
		return s
	}
	return "unknown"
}

// Path builds <prefix>/<domain>/<user>, slugging each component. The prefix
// may contain slashes for nested paths.
func (p *PassStore) path(secret *CyberArkSecret) string {
	var components []string
	for _, c := range strings.Split(p.Prefix, "/") {
		components = append(components, slugify(c))
	}
	components = append(components, slugify(secret.Domain), slugify(secret.Username))
	return path.Join(components...)
}

// pass insert reads the password once only in echo mode (-e); without it the
// password is read twice (enter + retype) and the second read hits EOF when
// stdin is a pipe, making insert fail silently.
func (p *PassStore) Save(secret *CyberArkSecret) error {
	return runPass(p.PassCommand, secret.Password, "insert", "-e", "-f", p.path(secret))
}

type CyberArkSecret struct {
	Username string `json:"u"`
	Domain   string `json:"d"`
	Password string `json:"p"`
}
