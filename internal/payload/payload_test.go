package payload

import (
	"strings"
	"testing"
)

func sampleFrp() Payload {
	return Payload{
		Name: "家里开发机",
		User: "deploy",
		Auth: "password",
		Transport: Transport{
			Kind: "frp", FrpsHost: "vps.example.com", FrpsPort: 7000, Visitee: "home-ssh",
		},
		Secrets: &Secrets{
			Password: "p@ss w0rd 含中文",
			Frp:      &FrpSecret{Token: "TOK-123", Sk: "SK-456"},
		},
	}
}

func TestEncodeDecodeRoundTripDeflate(t *testing.T) {
	in := sampleFrp()
	s, err := Encode(in, true)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if !strings.HasPrefix(s, Scheme+TagDeflate+"/") {
		t.Fatalf("expected i1 prefix, got %q", s)
	}
	out, err := Decode(s)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if out.Name != in.Name || out.User != in.User || out.Transport.Visitee != in.Transport.Visitee {
		t.Fatalf("round-trip mismatch: %+v", out)
	}
	if out.Secrets == nil || out.Secrets.Frp == nil || out.Secrets.Frp.Token != "TOK-123" {
		t.Fatalf("secrets lost in round-trip: %+v", out.Secrets)
	}
	if out.Secrets.Password != in.Secrets.Password {
		t.Fatalf("unicode password mangled: %q", out.Secrets.Password)
	}
}

func TestEncodeDecodeRoundTripPlain(t *testing.T) {
	in := sampleFrp()
	s, err := Encode(in, false)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if !strings.HasPrefix(s, Scheme+TagPlain+"/") {
		t.Fatalf("expected i0 prefix, got %q", s)
	}
	out, err := Decode(s)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if out.Transport.FrpsPort != 7000 {
		t.Fatalf("plain round-trip mismatch: %+v", out.Transport)
	}
}

func TestDeflateIsSmallerForRepetitivePayload(t *testing.T) {
	p := sampleFrp()
	p.Startup = strings.Repeat("echo hello world; ", 40)
	d, _ := Encode(p, true)
	pl, _ := Encode(p, false)
	if len(d) >= len(pl) {
		t.Fatalf("expected deflate (%d) smaller than plain (%d)", len(d), len(pl))
	}
}

func TestDecodeRejectsGarbage(t *testing.T) {
	cases := []string{
		"",
		"http://example.com",
		"burrow://",
		"burrow://i1",          // no slash
		"burrow://i9/aaaa",     // unknown tag
		"burrow://i1/!!!notb64", // bad base64
		"burrow://i0/" + "Zm9v", // base64 "foo" -> not JSON object... actually "foo" decodes; json fails
	}
	for _, c := range cases {
		if _, err := Decode(c); err == nil {
			t.Errorf("expected error decoding %q, got nil", c)
		}
	}
}

func TestValidate(t *testing.T) {
	ok := sampleFrp()
	if err := ok.Validate(); err != nil {
		t.Fatalf("valid payload rejected: %v", err)
	}

	bad := []struct {
		name string
		mut  func(*Payload)
	}{
		{"empty name", func(p *Payload) { p.Name = "  " }},
		{"empty user", func(p *Payload) { p.User = "" }},
		{"bad auth", func(p *Payload) { p.Auth = "totp" }},
		{"bad role", func(p *Payload) { p.Role = "ftp" }},
		{"bad transport kind", func(p *Payload) { p.Transport.Kind = "vpn" }},
		{"frp missing visitee", func(p *Payload) { p.Transport.Visitee = "" }},
		{"frp port range", func(p *Payload) { p.Transport.FrpsPort = 70000 }},
		{"direct missing host", func(p *Payload) {
			p.Transport = Transport{Kind: "direct", Port: 22}
		}},
	}
	for _, b := range bad {
		p := sampleFrp()
		b.mut(&p)
		if err := p.Validate(); err == nil {
			t.Errorf("%s: expected validation error, got nil", b.name)
		}
	}
}

func TestDirectTransportValidates(t *testing.T) {
	p := Payload{
		Name: "lan", User: "root", Auth: "private_key",
		Transport: Transport{Kind: "direct", Host: "192.168.1.10", Port: 22},
	}
	if err := p.Validate(); err != nil {
		t.Fatalf("direct payload rejected: %v", err)
	}
	out, err := roundTrip(p)
	if err != nil {
		t.Fatal(err)
	}
	if out.Transport.Host != "192.168.1.10" || out.Transport.Port != 22 {
		t.Fatalf("direct round-trip mismatch: %+v", out.Transport)
	}
}

func roundTrip(p Payload) (Payload, error) {
	s, err := Encode(p, true)
	if err != nil {
		return Payload{}, err
	}
	return Decode(s)
}
