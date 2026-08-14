package service

import (
	"os"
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
	cmd.Stderr = os.Stderr
	return cmd.Run()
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

func (p *PassStore) Save(secret *CyberArkSecret) error {
	return runPass(p.PassCommand, secret.Password, "insert", "-f", p.path(secret))
}

type CyberArkSecret struct {
	Username string `json:"u"`
	Domain   string `json:"d"`
	Password string `json:"p"`
}
