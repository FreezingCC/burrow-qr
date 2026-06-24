// Package frpc parses an frpc.toml just enough to pull out the values the iOS
// visitor needs: server address/port, auth token, and the stcp proxies
// (name + secretKey). The SSH login (user/credential) is NOT in frpc.toml and
// is supplied separately on the command line.
package frpc

import (
	"fmt"
	"os"
	"strings"

	toml "github.com/pelletier/go-toml/v2"
)

// Config is the subset of an frpc.toml we care about.
type Config struct {
	ServerAddr string
	ServerPort int
	Token      string
	Proxies    []Proxy
}

// Proxy is one [[proxies]] entry.
type Proxy struct {
	Name      string
	Type      string
	SecretKey string
	LocalPort int
}

// Parse reads and decodes an frpc.toml file.
func Parse(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read frpc config: %w", err)
	}
	// frp accepts both dotted keys (auth.token = "x") and [auth] tables; the TOML
	// decoder treats them identically, so a nested struct covers both.
	var raw struct {
		ServerAddr string `toml:"serverAddr"`
		ServerPort int    `toml:"serverPort"`
		Auth       struct {
			Token string `toml:"token"`
		} `toml:"auth"`
		Proxies []struct {
			Name      string `toml:"name"`
			Type      string `toml:"type"`
			SecretKey string `toml:"secretKey"`
			LocalPort int    `toml:"localPort"`
		} `toml:"proxies"`
	}
	if err := toml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parse frpc TOML: %w", err)
	}
	c := &Config{ServerAddr: raw.ServerAddr, ServerPort: raw.ServerPort, Token: raw.Auth.Token}
	for _, p := range raw.Proxies {
		c.Proxies = append(c.Proxies, Proxy{Name: p.Name, Type: p.Type, SecretKey: p.SecretKey, LocalPort: p.LocalPort})
	}
	return c, nil
}

// STCPProxies returns only the stcp proxies (the kind a Burrow visitor connects to).
func (c *Config) STCPProxies() []Proxy {
	var out []Proxy
	for _, p := range c.Proxies {
		if p.Type == "stcp" {
			out = append(out, p)
		}
	}
	return out
}

// SelectProxy picks the stcp proxy to encode.
//
//   - name != "": the proxy with that exact name (must be stcp).
//   - name == "" and exactly one stcp proxy: that one.
//   - otherwise: an error listing the candidates so the caller can pass --proxy.
func (c *Config) SelectProxy(name string) (*Proxy, error) {
	stcp := c.STCPProxies()
	if name != "" {
		for i := range stcp {
			if stcp[i].Name == name {
				return &stcp[i], nil
			}
		}
		return nil, fmt.Errorf("no stcp proxy named %q (have: %s)", name, proxyNames(stcp))
	}
	switch len(stcp) {
	case 1:
		return &stcp[0], nil
	case 0:
		return nil, fmt.Errorf("no stcp proxy found in frpc config (Burrow import needs an stcp proxy)")
	default:
		return nil, fmt.Errorf("multiple stcp proxies (%s); pick one with --proxy", proxyNames(stcp))
	}
}

func proxyNames(ps []Proxy) string {
	names := make([]string, 0, len(ps))
	for _, p := range ps {
		names = append(names, p.Name)
	}
	return strings.Join(names, ", ")
}
