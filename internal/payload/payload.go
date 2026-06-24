// Package payload defines the language-neutral connection import payload shared
// between the server-side generator (this tool) and the iOS Burrow client, plus
// the wire codec (JSON -> raw DEFLATE -> base64url -> burrow:// URL).
//
// The contract is intentionally a flat, explicitly-keyed JSON document. We do
// NOT mirror Swift's synthesized enum Codable shapes — both sides map this
// neutral schema to/from their own native types, and a golden cross-language
// test locks the two implementations together.
package payload

import (
	"bytes"
	"compress/flate"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

const (
	// Scheme is the custom URL scheme; doubles as the deep-link / AirDrop import scheme.
	Scheme = "burrow://"
	// TagDeflate marks import-format v1 with a raw-DEFLATE-compressed body.
	TagDeflate = "i1"
	// TagPlain marks import-format v1 with an uncompressed body (compat fallback).
	TagPlain = "i0"
	// MaxInflate caps decompressed size to defend against decompression bombs.
	// Mirrors the iOS decoder limit. A QR can't hold much input, so this is generous.
	MaxInflate = 256 << 10 // 256 KiB
)

// Transport is the neutral transport config (non-secret).
type Transport struct {
	Kind     string `json:"kind"` // "direct" | "frp"
	Host     string `json:"host,omitempty"`
	Port     int    `json:"port,omitempty"`
	FrpsHost string `json:"frpsHost,omitempty"`
	FrpsPort int    `json:"frpsPort,omitempty"`
	Visitee  string `json:"visitee,omitempty"`
}

// HTTP is the neutral HTTP endpoint config (role=http only).
type HTTP struct {
	Scheme     string `json:"scheme"` // "http" | "https"
	RemotePort int    `json:"remotePort"`
	EntryPath  string `json:"entryPath"`
}

// Forward is one neutral port-forward rule.
type Forward struct {
	Kind       string `json:"kind"` // "local" | "remote" | "dynamic"
	LocalPort  int    `json:"localPort"`
	RemoteHost string `json:"remoteHost"`
	RemotePort int    `json:"remotePort"`
	Label      string `json:"label,omitempty"`
}

// Jump is the neutral proxy-jump host config (non-secret).
type Jump struct {
	Host string `json:"host"`
	Port int    `json:"port"`
	User string `json:"user,omitempty"`
}

// FrpSecret carries the frp visitor token + secret key.
type FrpSecret struct {
	Token string `json:"token"`
	Sk    string `json:"sk"`
}

// BasicAuth carries HTTP Basic Auth credentials (role=http only).
type BasicAuth struct {
	User string `json:"user"`
	Pass string `json:"pass"`
}

// Secrets bundles every sensitive field. Omitted entirely in --no-secrets mode.
type Secrets struct {
	Password      string     `json:"password,omitempty"`
	PrivateKeyPEM string     `json:"privateKeyPEM,omitempty"`
	Passphrase    string     `json:"passphrase,omitempty"`
	Frp           *FrpSecret `json:"frp,omitempty"`
	BasicAuth     *BasicAuth `json:"basicAuth,omitempty"`
}

// Payload is the full neutral connection descriptor encoded into the QR.
type Payload struct {
	Name         string    `json:"name"`
	Role         string    `json:"role,omitempty"` // "ssh" (default) | "http"
	User         string    `json:"user"`
	Auth         string    `json:"auth"` // "password" | "private_key"
	Transport    Transport `json:"transport"`
	FrpLocalPort int       `json:"frpLocalPort,omitempty"`
	Startup      string    `json:"startup,omitempty"`
	Env          string    `json:"env,omitempty"`
	Tmux         bool      `json:"tmux,omitempty"`
	HTTP         *HTTP     `json:"http,omitempty"`
	Forwards     []Forward `json:"forwards,omitempty"`
	Jump         *Jump     `json:"jump,omitempty"`
	Secrets      *Secrets  `json:"secrets,omitempty"`
}

// RoleOrDefault returns the role, defaulting to "ssh".
func (p Payload) RoleOrDefault() string {
	if p.Role == "" {
		return "ssh"
	}
	return p.Role
}

// Validate checks required fields and value ranges before encoding.
func (p Payload) Validate() error {
	if strings.TrimSpace(p.Name) == "" {
		return fmt.Errorf("name is required")
	}
	if strings.TrimSpace(p.User) == "" {
		return fmt.Errorf("user is required")
	}
	switch p.Auth {
	case "password", "private_key":
	default:
		return fmt.Errorf("auth must be \"password\" or \"private_key\", got %q", p.Auth)
	}
	switch p.RoleOrDefault() {
	case "ssh", "http":
	default:
		return fmt.Errorf("role must be \"ssh\" or \"http\", got %q", p.Role)
	}
	switch p.Transport.Kind {
	case "direct":
		if strings.TrimSpace(p.Transport.Host) == "" {
			return fmt.Errorf("direct transport requires host")
		}
		if !validPort(p.Transport.Port) {
			return fmt.Errorf("direct transport port out of range: %d", p.Transport.Port)
		}
	case "frp":
		if strings.TrimSpace(p.Transport.FrpsHost) == "" {
			return fmt.Errorf("frp transport requires frpsHost")
		}
		if !validPort(p.Transport.FrpsPort) {
			return fmt.Errorf("frp transport frpsPort out of range: %d", p.Transport.FrpsPort)
		}
		if strings.TrimSpace(p.Transport.Visitee) == "" {
			return fmt.Errorf("frp transport requires visitee")
		}
	default:
		return fmt.Errorf("transport.kind must be \"direct\" or \"frp\", got %q", p.Transport.Kind)
	}
	if p.RoleOrDefault() == "http" && p.HTTP != nil {
		if !validPort(p.HTTP.RemotePort) {
			return fmt.Errorf("http remotePort out of range: %d", p.HTTP.RemotePort)
		}
	}
	return nil
}

func validPort(p int) bool { return p >= 1 && p <= 65535 }

// Encode marshals the payload and wraps it as a burrow:// import URL.
// When compress is true the body is raw-DEFLATE compressed (tag i1); otherwise
// it is stored verbatim (tag i0).
func Encode(p Payload, compress bool) (string, error) {
	raw, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	if !compress {
		return Scheme + TagPlain + "/" + base64.RawURLEncoding.EncodeToString(raw), nil
	}
	var buf bytes.Buffer
	w, err := flate.NewWriter(&buf, flate.BestCompression)
	if err != nil {
		return "", err
	}
	if _, err := w.Write(raw); err != nil {
		return "", err
	}
	if err := w.Close(); err != nil {
		return "", err
	}
	return Scheme + TagDeflate + "/" + base64.RawURLEncoding.EncodeToString(buf.Bytes()), nil
}

// Decode parses a burrow:// import URL back into a Payload. Used by tests and by
// any tooling that needs to round-trip; the production consumer is the iOS app.
func Decode(s string) (Payload, error) {
	var p Payload
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, Scheme) {
		return p, fmt.Errorf("not a burrow:// payload")
	}
	rest := strings.TrimPrefix(s, Scheme)
	tag, b64, ok := strings.Cut(rest, "/")
	if !ok {
		return p, fmt.Errorf("malformed payload: missing '/'")
	}
	data, err := base64.RawURLEncoding.DecodeString(b64)
	if err != nil {
		return p, fmt.Errorf("base64url decode: %w", err)
	}
	var raw []byte
	switch tag {
	case TagPlain:
		raw = data
	case TagDeflate:
		r := flate.NewReader(bytes.NewReader(data))
		defer r.Close()
		raw, err = io.ReadAll(io.LimitReader(r, MaxInflate+1))
		if err != nil {
			return p, fmt.Errorf("inflate: %w", err)
		}
		if len(raw) > MaxInflate {
			return p, fmt.Errorf("inflated payload exceeds %d bytes", MaxInflate)
		}
	default:
		return p, fmt.Errorf("unknown format tag %q", tag)
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return p, fmt.Errorf("json: %w", err)
	}
	return p, nil
}
