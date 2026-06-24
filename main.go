// Command burrow-qr generates a QR code that the Burrow iOS app can scan to
// create a connection without retyping long error-prone fields (frp token/sk,
// host/port, credentials).
//
// Usage:
//
//	burrow-qr frp    --name "家里开发机" --user deploy --auth password \
//	                 --frps-host vps.example.com --frps-port 7000 --visitee home-ssh \
//	                 --frp-token TOK --frp-sk SK --password 'p@ss'
//
//	burrow-qr direct --name "局域网" --user root --auth private_key \
//	                 --host 192.168.1.10 --port 22 --private-key-file ~/.ssh/id_ed25519
//
//	burrow-qr from-frpc --config /etc/frp/frpc.toml --proxy ssh \
//	                 --user deploy --private-key-file ~/.ssh/id_ed25519
//
// Add --png out.png to also write an image, --no-secrets to share a skeleton,
// --print-url to print the raw burrow:// string.
package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/FreezingCC/burrow-qr/internal/frpc"
	"github.com/FreezingCC/burrow-qr/internal/payload"
	"github.com/FreezingCC/burrow-qr/internal/qr"
)

// version is injected at build time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

const usage = `burrow-qr — 生成 Burrow 连接导入二维码

用法:
  burrow-qr frp       [flags]   # frp 隧道连接（手动填 frp 值）
  burrow-qr direct    [flags]   # 直连 SSH
  burrow-qr from-frpc [flags]   # 直接读 frpc.toml 自动填 frp 值（推荐在服务器上用）

通用 flags:
  --name        连接显示名（必填）
  --user        SSH 用户名（必填）
  --auth        password | private_key（默认 password）
  --role        ssh | http（默认 ssh）
  --password    SSH 密码（auth=password）
  --private-key-file  SSH 私钥文件路径（auth=private_key；推荐 ed25519，体积小）
  --passphrase  私钥口令（加密私钥时）
  --no-secrets  不把密钥写进二维码，只导出非敏感骨架
  --png FILE    额外输出 PNG 图片
  --ec L|M|Q|H  纠错级别（默认 M）
  --invert      深色终端反色（或直接用 --png）
  --plain       不压缩（i0，跨语言兼容兜底）
  --print-url   同时打印 burrow:// 原文（含密钥，注意 scrollback）

frp flags:
  --frps-host --frps-port --visitee --frp-token --frp-sk

direct flags:
  --host --port

from-frpc flags:
  --config FILE  frpc.toml 路径（默认自动定位：运行中进程 -c / systemd / 常见路径）
  --proxy NAME   用哪个 stcp proxy（配置里有多个 stcp 时必填）
  （SSH 登录仍需 --user + --password/--private-key-file，这些不在 frpc.toml 里）

http role flags:
  --http-scheme http|https  --http-port  --http-path  --http-user  --http-pass
`

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "-h", "--help", "help":
		fmt.Fprint(stdout, usage)
		return 0
	case "-v", "--version", "version":
		fmt.Fprintln(stdout, "burrow-qr "+version)
		return 0
	case "frp", "direct", "from-frpc":
	default:
		fmt.Fprintf(stderr, "未知子命令 %q\n\n%s", args[0], usage)
		return 2
	}

	opts, err := parseOptions(args[0], args[1:])
	if err != nil {
		fmt.Fprintf(stderr, "参数错误: %v\n", err)
		return 2
	}

	if args[0] == "from-frpc" {
		if err := applyFrpcConfig(opts, stderr); err != nil {
			fmt.Fprintf(stderr, "读取 frpc 配置失败: %v\n", err)
			return 1
		}
	}

	p, err := opts.toPayload()
	if err != nil {
		fmt.Fprintf(stderr, "配置错误: %v\n", err)
		return 1
	}

	url, err := payload.Encode(p, !opts.plain)
	if err != nil {
		fmt.Fprintf(stderr, "编码失败: %v\n", err)
		return 1
	}

	level, err := qr.ParseLevel(opts.ecLevel)
	if err != nil {
		fmt.Fprintf(stderr, "%v\n", err)
		return 2
	}

	if opts.png != "" {
		if err := qr.WritePNG(url, level, 512, opts.png); err != nil {
			fmt.Fprintf(stderr, "%s\n", encodeHint(err))
			return 1
		}
		fmt.Fprintf(stdout, "已写入 %s\n", opts.png)
	} else {
		term, err := qr.Terminal(url, level, opts.invert)
		if err != nil {
			fmt.Fprintf(stderr, "%s\n", encodeHint(err))
			return 1
		}
		fmt.Fprint(stdout, term)
	}

	if opts.printURL {
		fmt.Fprintln(stdout, url)
	}

	if p.Secrets != nil {
		fmt.Fprint(stderr, "\n⚠️  此二维码包含登录密钥（密码/私钥/frp token/sk）。\n"+
			"    仅在你信任的环境扫描，请勿拍照转发或长期留存。\n"+
			"    如需分享非敏感骨架，加 --no-secrets。\n")
	}
	return 0
}

// encodeHint augments a "content too large" QR error with actionable advice.
func encodeHint(err error) string {
	msg := err.Error()
	if strings.Contains(strings.ToLower(msg), "too long") || strings.Contains(msg, "too much data") {
		return "二维码内容过大: " + msg + "\n  建议: 用 --no-secrets，或私钥改用 ed25519（远小于 RSA），或 --ec L 降低纠错。"
	}
	return "渲染失败: " + msg
}

type options struct {
	kind, name, role, user, auth string
	host                         string
	port                         int
	frpsHost                     string
	frpsPort                     int
	visitee, frpToken, frpSk     string
	password, privateKeyFile     string
	passphrase                   string
	httpScheme                   string
	httpPort                     int
	httpPath, httpUser, httpPass string
	noSecrets, invert, plain     bool
	printURL                     bool
	png, ecLevel                 string
	configPath, proxyName        string // from-frpc
}

// applyFrpcConfig fills the frp transport fields from an frpc.toml so the user
// only has to supply the SSH login (which isn't in frpc.toml). When --config is
// empty it auto-discovers the active config (running process / systemd / common paths).
func applyFrpcConfig(o *options, stderr io.Writer) error {
	path := o.configPath
	if path == "" {
		p, err := frpc.Discover()
		if err != nil {
			return err
		}
		path = p
		fmt.Fprintf(stderr, "已自动定位 frpc 配置: %s\n", path)
	}
	cfg, err := frpc.Parse(path)
	if err != nil {
		return err
	}
	proxy, err := cfg.SelectProxy(o.proxyName)
	if err != nil {
		return err
	}
	o.kind = "frp"
	o.frpsHost = cfg.ServerAddr
	o.frpsPort = cfg.ServerPort
	o.frpToken = cfg.Token
	o.visitee = proxy.Name
	o.frpSk = proxy.SecretKey
	if o.name == "" {
		o.name = proxy.Name
	}
	return nil
}

// toPayload maps parsed options into a validated neutral Payload.
func (o *options) toPayload() (payload.Payload, error) {
	auth := o.auth
	if auth == "" {
		auth = "password"
	}
	role := o.role
	if role == "" {
		role = "ssh"
	}

	t := payload.Transport{Kind: o.kind}
	switch o.kind {
	case "direct":
		t.Host = o.host
		t.Port = o.port
	case "frp":
		t.FrpsHost = o.frpsHost
		t.FrpsPort = o.frpsPort
		t.Visitee = o.visitee
	default:
		return payload.Payload{}, fmt.Errorf("internal: bad kind %q", o.kind)
	}

	p := payload.Payload{
		Name:      o.name,
		Role:      role,
		User:      o.user,
		Auth:      auth,
		Transport: t,
	}

	if role == "http" {
		scheme := o.httpScheme
		if scheme == "" {
			scheme = "https"
		}
		path := o.httpPath
		if path == "" {
			path = "/"
		}
		p.HTTP = &payload.HTTP{Scheme: scheme, RemotePort: o.httpPort, EntryPath: path}
	}

	if !o.noSecrets {
		s := &payload.Secrets{}
		switch auth {
		case "password":
			s.Password = o.password
		case "private_key":
			if o.privateKeyFile != "" {
				pem, err := os.ReadFile(o.privateKeyFile)
				if err != nil {
					return payload.Payload{}, fmt.Errorf("读取私钥文件: %w", err)
				}
				s.PrivateKeyPEM = string(pem)
			}
			s.Passphrase = o.passphrase
		}
		if o.kind == "frp" {
			s.Frp = &payload.FrpSecret{Token: o.frpToken, Sk: o.frpSk}
		}
		if role == "http" && (o.httpUser != "" || o.httpPass != "") {
			s.BasicAuth = &payload.BasicAuth{User: o.httpUser, Pass: o.httpPass}
		}
		// Only attach secrets if anything meaningful was provided.
		if !secretsEmpty(s) {
			p.Secrets = s
		}
	}

	if err := p.Validate(); err != nil {
		return payload.Payload{}, err
	}
	return p, nil
}

func secretsEmpty(s *payload.Secrets) bool {
	return s.Password == "" && s.PrivateKeyPEM == "" && s.Passphrase == "" &&
		s.Frp == nil && s.BasicAuth == nil
}
