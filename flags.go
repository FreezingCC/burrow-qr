package main

import (
	"flag"
	"io"
)

// parseOptions registers and parses the flags for a subcommand (frp|direct).
func parseOptions(kind string, args []string) (*options, error) {
	o := &options{kind: kind}
	fs := flag.NewFlagSet("burrow-qr "+kind, flag.ContinueOnError)
	fs.SetOutput(io.Discard) // we render usage ourselves

	fs.StringVar(&o.name, "name", "", "连接显示名")
	fs.StringVar(&o.role, "role", "ssh", "ssh | http")
	fs.StringVar(&o.user, "user", "", "SSH 用户名")
	fs.StringVar(&o.auth, "auth", "password", "password | private_key")

	fs.StringVar(&o.password, "password", "", "SSH 密码")
	fs.StringVar(&o.privateKeyFile, "private-key-file", "", "SSH 私钥文件路径")
	fs.StringVar(&o.passphrase, "passphrase", "", "私钥口令")

	fs.BoolVar(&o.noSecrets, "no-secrets", false, "不写入密钥，只导出骨架")
	fs.StringVar(&o.png, "png", "", "额外输出 PNG 文件路径")
	fs.StringVar(&o.ecLevel, "ec", "M", "纠错级别 L|M|Q|H")
	fs.BoolVar(&o.invert, "invert", false, "深色终端反色")
	fs.BoolVar(&o.plain, "plain", false, "不压缩（i0 兜底）")
	fs.BoolVar(&o.printURL, "print-url", false, "同时打印 burrow:// 原文")

	// http role
	fs.StringVar(&o.httpScheme, "http-scheme", "https", "http | https（role=http）")
	fs.IntVar(&o.httpPort, "http-port", 0, "HTTP 远端端口（role=http）")
	fs.StringVar(&o.httpPath, "http-path", "/", "HTTP 入口路径（role=http）")
	fs.StringVar(&o.httpUser, "http-user", "", "HTTP Basic Auth 用户名")
	fs.StringVar(&o.httpPass, "http-pass", "", "HTTP Basic Auth 密码")

	switch kind {
	case "direct":
		fs.StringVar(&o.host, "host", "", "SSH 主机")
		fs.IntVar(&o.port, "port", 22, "SSH 端口")
	case "frp":
		fs.StringVar(&o.frpsHost, "frps-host", "", "frps 服务器地址")
		fs.IntVar(&o.frpsPort, "frps-port", 7000, "frps 端口")
		fs.StringVar(&o.visitee, "visitee", "", "visitee 名称")
		fs.StringVar(&o.frpToken, "frp-token", "", "frp token")
		fs.StringVar(&o.frpSk, "frp-sk", "", "frp 预共享 secretKey")
	case "from-frpc":
		fs.StringVar(&o.configPath, "config", "/etc/frp/frpc.toml", "frpc.toml 路径")
		fs.StringVar(&o.proxyName, "proxy", "", "用哪个 stcp proxy（有多个 stcp 时必填）")
	}

	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	return o, nil
}
