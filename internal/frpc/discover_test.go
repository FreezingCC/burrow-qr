package frpc

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseConfigArg(t *testing.T) {
	cases := []struct {
		in   []string
		want string
	}{
		{[]string{"/usr/local/bin/frpc", "-c", "/etc/frp/frpc.toml"}, "/etc/frp/frpc.toml"},
		{[]string{"frpc", "--config", "/x/frpc.toml"}, "/x/frpc.toml"},
		{[]string{"frpc", "-c=/y/frpc.toml"}, "/y/frpc.toml"},
		{[]string{"frpc", "--config=/z/frpc.toml"}, "/z/frpc.toml"},
		{[]string{"frpc"}, ""},
		{[]string{"frpc", "-c"}, ""}, // dangling
	}
	for _, c := range cases {
		if got := parseConfigArg(c.in); got != c.want {
			t.Errorf("parseConfigArg(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestLooksLikeFrpc(t *testing.T) {
	if !looksLikeFrpc([]string{"/usr/local/bin/frpc", "-c", "x"}) {
		t.Error("should match /usr/local/bin/frpc")
	}
	if looksLikeFrpc([]string{"/usr/local/bin/frps", "-c", "x"}) {
		t.Error("must NOT match frps (server)")
	}
	if looksLikeFrpc([]string{"grep", "frpc"}) {
		t.Error("must NOT match 'grep frpc'")
	}
}

func TestExtractFromPS(t *testing.T) {
	ps := "/sbin/init\n" +
		"grep frpc\n" +
		"/usr/local/bin/frpc -c /etc/frp/frpc.toml\n" +
		"/usr/local/bin/frps -c /etc/frp/frps.toml\n"
	if got := extractFromPS(ps); got != "/etc/frp/frpc.toml" {
		t.Fatalf("extractFromPS = %q", got)
	}
	if got := extractFromPS("nothing here\n/bin/bash\n"); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
}

func TestExtractFromSystemd(t *testing.T) {
	// `systemctl show -p ExecStart --value frpc` form
	argv := "{ path=/usr/local/bin/frpc ; argv[]=/usr/local/bin/frpc -c /etc/frp/frpc.toml ; ignore_errors=no }"
	if got := extractFromSystemd(argv); got != "/etc/frp/frpc.toml" {
		t.Fatalf("argv form = %q", got)
	}
	// `systemctl cat` ExecStart= form
	cat := "[Service]\nExecStart=/usr/local/bin/frpc -c /opt/frp/frpc.toml\nRestart=always\n"
	if got := extractFromSystemd(cat); got != "/opt/frp/frpc.toml" {
		t.Fatalf("ExecStart form = %q", got)
	}
}

func TestFirstExisting(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "frpc.toml")
	os.WriteFile(real, []byte("x"), 0o600)
	got := firstExisting([]string{
		filepath.Join(dir, "nope.toml"),
		dir, // a directory must be skipped
		real,
	})
	if got != real {
		t.Fatalf("firstExisting = %q, want %q", got, real)
	}
	if firstExisting([]string{filepath.Join(dir, "none")}) != "" {
		t.Error("expected empty when nothing exists")
	}
}
