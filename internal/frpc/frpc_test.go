package frpc

import (
	"os"
	"path/filepath"
	"testing"
)

const sample = `serverAddr = "42.193.118.45"
serverPort = 39621
auth.token = "tok123"

[[proxies]]
name = "ssh"
type = "stcp"
localIP = "127.0.0.1"
localPort = 22
secretKey = "sk-ssh"

[[proxies]]
name = "dash"
type = "stcp"
localPort = 9119
secretKey = "sk-dash"
`

func write(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "frpc.toml")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestParse(t *testing.T) {
	c, err := Parse(write(t, sample))
	if err != nil {
		t.Fatal(err)
	}
	if c.ServerAddr != "42.193.118.45" || c.ServerPort != 39621 || c.Token != "tok123" {
		t.Fatalf("server fields: %+v", c)
	}
	if len(c.Proxies) != 2 {
		t.Fatalf("want 2 proxies, got %d", len(c.Proxies))
	}
}

func TestSelectProxyByName(t *testing.T) {
	c, _ := Parse(write(t, sample))
	p, err := c.SelectProxy("ssh")
	if err != nil {
		t.Fatal(err)
	}
	if p.SecretKey != "sk-ssh" || p.LocalPort != 22 {
		t.Fatalf("proxy: %+v", p)
	}
}

func TestSelectProxyAmbiguous(t *testing.T) {
	c, _ := Parse(write(t, sample))
	if _, err := c.SelectProxy(""); err == nil {
		t.Fatal("expected ambiguity error for 2 stcp proxies")
	}
}

func TestSelectProxySingleAuto(t *testing.T) {
	single := "serverAddr=\"h\"\nserverPort=7000\nauth.token=\"t\"\n[[proxies]]\nname=\"only\"\ntype=\"stcp\"\nlocalPort=22\nsecretKey=\"sk\"\n"
	c, _ := Parse(write(t, single))
	p, err := c.SelectProxy("")
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "only" {
		t.Fatalf("got %+v", p)
	}
}

func TestSelectProxyNotFound(t *testing.T) {
	c, _ := Parse(write(t, sample))
	if _, err := c.SelectProxy("nope"); err == nil {
		t.Fatal("expected not-found error")
	}
}

func TestBracketAuthTable(t *testing.T) {
	cfg := "serverAddr=\"h\"\nserverPort=7000\n[auth]\ntoken=\"bracket-tok\"\n[[proxies]]\nname=\"only\"\ntype=\"stcp\"\nlocalPort=22\nsecretKey=\"sk\"\n"
	c, err := Parse(write(t, cfg))
	if err != nil {
		t.Fatal(err)
	}
	if c.Token != "bracket-tok" {
		t.Fatalf("token=%q", c.Token)
	}
}
