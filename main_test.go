package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/FreezingCC/burrow-qr/internal/payload"
)

func TestRunFromFrpcEndToEnd(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "frpc.toml")
	os.WriteFile(cfg, []byte("serverAddr = \"42.193.118.45\"\nserverPort = 39621\nauth.token = \"tok123\"\n\n[[proxies]]\nname = \"ssh\"\ntype = \"stcp\"\nlocalPort = 22\nsecretKey = \"sk-ssh\"\n\n[[proxies]]\nname = \"dash\"\ntype = \"stcp\"\nlocalPort = 9119\nsecretKey = \"sk-dash\"\n"), 0o600)

	var out, errOut bytes.Buffer
	code := run([]string{
		"from-frpc", "--config", cfg, "--proxy", "ssh",
		"--user", "freezing", "--auth", "password", "--password", "pw",
		"--png", filepath.Join(dir, "q.png"), "--print-url",
	}, &out, &errOut)
	if code != 0 {
		t.Fatalf("exit=%d stderr=%s", code, errOut.String())
	}

	var url string
	for _, line := range strings.Split(out.String(), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), payload.Scheme) {
			url = strings.TrimSpace(line)
		}
	}
	p, err := payload.Decode(url)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	// frp 值来自 toml，密钥来自 flag
	if p.Transport.FrpsHost != "42.193.118.45" || p.Transport.FrpsPort != 39621 || p.Transport.Visitee != "ssh" {
		t.Fatalf("transport from toml wrong: %+v", p.Transport)
	}
	if p.Secrets == nil || p.Secrets.Frp == nil || p.Secrets.Frp.Sk != "sk-ssh" || p.Secrets.Frp.Token != "tok123" {
		t.Fatalf("frp secrets from toml wrong: %+v", p.Secrets)
	}
	if p.Name != "ssh" { // 未给 --name 时默认用 proxy 名
		t.Errorf("expected default name 'ssh', got %q", p.Name)
	}
}

func TestRunFromFrpcAmbiguousProxyFails(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "frpc.toml")
	os.WriteFile(cfg, []byte("serverAddr=\"h\"\nserverPort=7000\nauth.token=\"t\"\n[[proxies]]\nname=\"a\"\ntype=\"stcp\"\nlocalPort=22\nsecretKey=\"s1\"\n[[proxies]]\nname=\"b\"\ntype=\"stcp\"\nlocalPort=80\nsecretKey=\"s2\"\n"), 0o600)
	var out, errOut bytes.Buffer
	// 没给 --proxy，两个 stcp → 报错退出 1
	if code := run([]string{"from-frpc", "--config", cfg, "--user", "u", "--password", "p"}, &out, &errOut); code != 1 {
		t.Fatalf("expected exit 1 for ambiguous proxy, got %d", code)
	}
}

func TestToPayloadFrpWithSecrets(t *testing.T) {
	o, err := parseOptions("frp", []string{
		"--name", "家里开发机", "--user", "deploy", "--auth", "password",
		"--frps-host", "vps.example.com", "--frps-port", "7000", "--visitee", "home-ssh",
		"--frp-token", "TOK", "--frp-sk", "SK", "--password", "pw",
	})
	if err != nil {
		t.Fatal(err)
	}
	p, err := o.toPayload()
	if err != nil {
		t.Fatal(err)
	}
	if p.Transport.Kind != "frp" || p.Transport.Visitee != "home-ssh" {
		t.Fatalf("transport: %+v", p.Transport)
	}
	if p.Secrets == nil || p.Secrets.Frp == nil || p.Secrets.Frp.Token != "TOK" || p.Secrets.Password != "pw" {
		t.Fatalf("secrets: %+v", p.Secrets)
	}
}

func TestToPayloadNoSecrets(t *testing.T) {
	o, _ := parseOptions("frp", []string{
		"--name", "n", "--user", "u",
		"--frps-host", "h", "--frps-port", "7000", "--visitee", "v",
		"--frp-token", "TOK", "--frp-sk", "SK", "--password", "pw",
		"--no-secrets",
	})
	p, err := o.toPayload()
	if err != nil {
		t.Fatal(err)
	}
	if p.Secrets != nil {
		t.Fatalf("expected no secrets, got %+v", p.Secrets)
	}
}

func TestToPayloadPrivateKeyFile(t *testing.T) {
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "id_ed25519")
	const pem = "-----BEGIN OPENSSH PRIVATE KEY-----\nAAAA\n-----END OPENSSH PRIVATE KEY-----\n"
	if err := os.WriteFile(keyPath, []byte(pem), 0o600); err != nil {
		t.Fatal(err)
	}
	o, _ := parseOptions("direct", []string{
		"--name", "lan", "--user", "root", "--auth", "private_key",
		"--host", "192.168.1.10", "--port", "22",
		"--private-key-file", keyPath, "--passphrase", "hunter2",
	})
	p, err := o.toPayload()
	if err != nil {
		t.Fatal(err)
	}
	if p.Secrets == nil || p.Secrets.PrivateKeyPEM != pem || p.Secrets.Passphrase != "hunter2" {
		t.Fatalf("private key not loaded: %+v", p.Secrets)
	}
}

func TestRunEndToEndDecodes(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{
		"frp", "--name", "家里", "--user", "deploy",
		"--frps-host", "vps", "--frps-port", "7000", "--visitee", "home-ssh",
		"--frp-token", "TOK", "--frp-sk", "SK", "--password", "pw",
		"--print-url",
	}, &out, &errOut)
	if code != 0 {
		t.Fatalf("run exit=%d stderr=%s", code, errOut.String())
	}

	var url string
	for _, line := range strings.Split(out.String(), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), payload.Scheme) {
			url = strings.TrimSpace(line)
			break
		}
	}
	if url == "" {
		t.Fatal("no burrow:// url printed")
	}
	p, err := payload.Decode(url)
	if err != nil {
		t.Fatalf("decode printed url: %v", err)
	}
	if p.Name != "家里" || p.Secrets == nil || p.Secrets.Frp.Sk != "SK" {
		t.Fatalf("decoded payload wrong: %+v", p)
	}
	// Secrets present -> warning on stderr.
	if !strings.Contains(errOut.String(), "密钥") {
		t.Errorf("expected secret warning on stderr, got %q", errOut.String())
	}
}

func TestRunUnknownSubcommand(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"bogus"}, &out, &errOut); code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

func TestRunMissingRequiredFails(t *testing.T) {
	var out, errOut bytes.Buffer
	// frp without visitee -> validation error -> exit 1
	code := run([]string{"frp", "--name", "n", "--user", "u", "--frps-host", "h"}, &out, &errOut)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d (stderr=%s)", code, errOut.String())
	}
}
