package ssh

import (
	"strings"
	"testing"

	"github.com/Jacobo0312/shellport/internal/model"
)

// --- BuildArgs ---

func TestBuildArgs_Basic(t *testing.T) {
	args, err := BuildArgs(model.Host{User: "deploy", Host: "10.0.1.1", Port: "22"})
	if err != nil {
		t.Fatal(err)
	}
	if len(args) != 1 || args[0] != "deploy@10.0.1.1" {
		t.Errorf("unexpected args: %v", args)
	}
}

func TestBuildArgs_WithIdentity(t *testing.T) {
	args, err := BuildArgs(model.Host{User: "deploy", Host: "10.0.1.1", Port: "22", IdentityFile: "/key"})
	if err != nil {
		t.Fatal(err)
	}
	if len(args) != 3 || args[0] != "-i" || args[1] != "/key" {
		t.Errorf("unexpected args: %v", args)
	}
}

func TestBuildArgs_WithCustomPort(t *testing.T) {
	args, err := BuildArgs(model.Host{User: "deploy", Host: "10.0.1.1", Port: "2222"})
	if err != nil {
		t.Fatal(err)
	}
	if len(args) != 3 || args[0] != "-p" || args[1] != "2222" {
		t.Errorf("unexpected args: %v", args)
	}
}

func TestBuildArgs_FullOptions(t *testing.T) {
	args, err := BuildArgs(model.Host{User: "root", Host: "srv", Port: "3333", IdentityFile: "/k"})
	if err != nil {
		t.Fatal(err)
	}
	if len(args) != 5 {
		t.Fatalf("expected 5 args, got %d: %v", len(args), args)
	}
	if args[0] != "-i" || args[2] != "-p" || args[4] != "root@srv" {
		t.Errorf("unexpected args: %v", args)
	}
}

func TestBuildArgs_EmptyPort(t *testing.T) {
	args, err := BuildArgs(model.Host{User: "u", Host: "h", Port: ""})
	if err != nil {
		t.Fatal(err)
	}
	if len(args) != 1 {
		t.Errorf("expected 1 arg for empty port, got %v", args)
	}
}

func TestBuildArgs_RejectsInjection(t *testing.T) {
	cases := []model.Host{
		{Host: "host; rm -rf /", User: "u"},
		{Host: "valid", User: "user$(whoami)"},
		{Host: "valid", Port: "22 -o ProxyCommand=evil"},
		{Host: "valid", IdentityFile: "/key;rm -rf /"},
		{Host: "valid", IdentityFile: "/key`whoami`"},
	}
	for _, h := range cases {
		_, err := BuildArgs(h)
		if err == nil {
			t.Errorf("expected error for %+v", h)
		}
	}
}

// --- ParseArgs ---

func TestParseArgs_UserAtHost(t *testing.T) {
	h, u, p := ParseArgs([]string{"deploy@10.0.1.1"})
	if h != "10.0.1.1" || u != "deploy" || p != "22" {
		t.Errorf("got h=%q u=%q p=%q", h, u, p)
	}
}

func TestParseArgs_HostOnly(t *testing.T) {
	h, u, p := ParseArgs([]string{"10.0.1.1"})
	if h != "10.0.1.1" || u != "" || p != "22" {
		t.Errorf("got h=%q u=%q p=%q", h, u, p)
	}
}

func TestParseArgs_CustomPort(t *testing.T) {
	h, u, p := ParseArgs([]string{"-p", "2222", "deploy@host"})
	if h != "host" || u != "deploy" || p != "2222" {
		t.Errorf("got h=%q u=%q p=%q", h, u, p)
	}
}

func TestParseArgs_UserFlag(t *testing.T) {
	h, u, _ := ParseArgs([]string{"-l", "admin", "10.0.1.1"})
	if h != "10.0.1.1" || u != "admin" {
		t.Errorf("got h=%q u=%q", h, u)
	}
}

func TestParseArgs_MultipleFlags(t *testing.T) {
	h, u, p := ParseArgs([]string{
		"-i", "/key", "-o", "Opt=val", "-p", "3333", "-F", "/cfg", "root@srv",
	})
	if h != "srv" || u != "root" || p != "3333" {
		t.Errorf("got h=%q u=%q p=%q", h, u, p)
	}
}

func TestParseArgs_BooleanFlags(t *testing.T) {
	h, u, _ := ParseArgs([]string{"-v", "-N", "deploy@host"})
	if h != "host" || u != "deploy" {
		t.Errorf("got h=%q u=%q", h, u)
	}
}

func TestParseArgs_Empty(t *testing.T) {
	h, u, p := ParseArgs(nil)
	if h != "" || u != "" || p != "22" {
		t.Errorf("got h=%q u=%q p=%q", h, u, p)
	}
}

func TestParseArgs_PortFlagAtEnd(t *testing.T) {
	_, _, p := ParseArgs([]string{"user@host", "-p"})
	if p != "22" {
		t.Errorf("expected default port, got %q", p)
	}
}

func TestParseArgs_UserFlagAtEnd(t *testing.T) {
	_, u, _ := ParseArgs([]string{"host", "-l"})
	if u != "" {
		t.Errorf("expected empty user, got %q", u)
	}
}

func TestParseArgs_AllValueFlags(t *testing.T) {
	flags := []string{
		"-J", "jmp", "-L", "8080:lo:80", "-R", "9:lo:9", "-D", "1080",
		"-W", "h:p", "-b", "a", "-c", "c", "-E", "l", "-e", "e",
		"-S", "s", "-w", "w", "-O", "o", "-B", "b",
	}
	args := append(flags, "user@target")
	h, u, _ := ParseArgs(args)
	if h != "target" || u != "user" {
		t.Errorf("got h=%q u=%q", h, u)
	}
}

// --- Command ---

func TestCommand(t *testing.T) {
	cmd := Command([]string{"-p", "2222", "user@host"})
	if len(cmd.Args) < 4 {
		t.Fatalf("expected >= 4 args, got %v", cmd.Args)
	}
}

// --- FindBinary ---

func TestFindBinary_NotFound(t *testing.T) {
	p := FindBinary("nonexistent-bin-" + t.Name())
	if p != "" {
		t.Errorf("expected empty, got %q", p)
	}
}

func TestFindBinary_SSH(t *testing.T) {
	p := FindBinary("ssh")
	if p == "" {
		t.Skip("ssh not in PATH")
	}
	if !strings.Contains(p, "ssh") {
		t.Errorf("unexpected path: %q", p)
	}
}

// --- FindShellport ---

func TestFindShellport_Fallback(t *testing.T) {
	r := FindShellport()
	if r == "" {
		t.Error("expected non-empty")
	}
}
