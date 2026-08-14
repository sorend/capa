package service

import "testing"

func TestPath(t *testing.T) {
	cases := []struct {
		prefix string
		secret CyberArkSecret
		want   string
	}{
		{"cyberark", CyberArkSecret{Username: "jdoe", Domain: "corp.example.com", Password: "x"}, "cyberark/corp-example-com/jdoe"},
		{"work/cyberark", CyberArkSecret{Username: "JÅnne", Domain: "corp.example.com", Password: "x"}, "work/cyberark/corp-example-com/janne"},
		{"cyberark", CyberArkSecret{Username: "jdoe", Domain: "", Password: "x"}, "cyberark/unknown/jdoe"},
		{"cyberark", CyberArkSecret{Username: "!!!", Domain: "corp", Password: "x"}, "cyberark/corp/unknown"},
		{"cyberark", CyberArkSecret{Username: "DOMAIN\\user", Domain: "addr:1", Password: "x"}, "cyberark/addr-1/domain-user"},
	}
	for _, c := range cases {
		ps := &PassStore{PassCommand: "pass", Prefix: c.prefix}
		if got := ps.path(&c.secret); got != c.want {
			t.Errorf("path(%q, %+v) = %q, want %q", c.prefix, c.secret, got, c.want)
		}
	}
}
