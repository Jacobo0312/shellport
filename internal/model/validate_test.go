package model

import (
	"strings"
	"testing"
)

func TestValidateHost_Valid(t *testing.T) {
	cases := []Host{
		{Host: "10.0.1.1", User: "deploy", Port: "22"},
		{Host: "my-server.example.com", User: "admin", Port: "2222"},
		{Host: "192.168.1.1", User: "ec2-user", Port: "22", IdentityFile: "/home/user/.ssh/id_rsa"},
		{Host: "[::1]", User: "root", Port: "22"},
		{Host: "server_01", User: "user.name", Port: "65535"},
		{Host: "server", User: "", Port: ""},
	}
	for _, h := range cases {
		if err := ValidateHost(h); err != nil {
			t.Errorf("expected valid for %+v, got: %v", h, err)
		}
	}
}

func TestValidateHost_EmptyHost(t *testing.T) {
	err := ValidateHost(Host{})
	if err == nil || !strings.Contains(err.Error(), "host is required") {
		t.Errorf("expected 'host is required', got: %v", err)
	}
}

func TestValidateHost_BadHost(t *testing.T) {
	badHosts := []string{
		"host; rm -rf /",
		"host && echo pwned",
		"host`whoami`",
		"host$(id)",
		"host with spaces",
		"host|cat /etc/passwd",
	}
	for _, h := range badHosts {
		err := ValidateHost(Host{Host: h})
		if err == nil {
			t.Errorf("expected error for host %q", h)
		}
	}
}

func TestValidateHost_BadUser(t *testing.T) {
	badUsers := []string{
		"user; rm -rf /",
		"user name",
		"user`id`",
		"user$(whoami)",
	}
	for _, u := range badUsers {
		err := ValidateHost(Host{Host: "valid", User: u})
		if err == nil {
			t.Errorf("expected error for user %q", u)
		}
	}
}

func TestValidateHost_BadPort(t *testing.T) {
	badPorts := []string{
		"abc",
		"0",
		"65536",
		"-1",
		"22; echo pwned",
		"22 -o ProxyCommand=evil",
	}
	for _, p := range badPorts {
		err := ValidateHost(Host{Host: "valid", Port: p})
		if err == nil {
			t.Errorf("expected error for port %q", p)
		}
	}
}

func TestValidateHost_BadIdentityFile(t *testing.T) {
	badPaths := []string{
		"/key; rm -rf /",
		"/key`whoami`",
		"/key$(id)",
		"/key&echo",
		"/key|cat",
		"/path\x00null",
	}
	for _, p := range badPaths {
		err := ValidateHost(Host{Host: "valid", IdentityFile: p})
		if err == nil {
			t.Errorf("expected error for identity %q", p)
		}
	}
}

func TestValidateHost_BadID(t *testing.T) {
	badIDs := []string{
		"id with spaces",
		"id;injection",
		"id`whoami`",
	}
	for _, id := range badIDs {
		err := ValidateHost(Host{Host: "valid", ID: id})
		if err == nil {
			t.Errorf("expected error for ID %q", id)
		}
	}
}

func TestValidateHost_ValidIdentityPaths(t *testing.T) {
	validPaths := []string{
		"/home/user/.ssh/id_rsa",
		"~/.ssh/key",
		"/path/to/key-name_v2",
		"relative/path/key",
	}
	for _, p := range validPaths {
		err := ValidateHost(Host{Host: "valid", IdentityFile: p})
		if err != nil {
			t.Errorf("expected valid for identity %q, got: %v", p, err)
		}
	}
}
