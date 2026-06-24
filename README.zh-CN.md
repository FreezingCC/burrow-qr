[English](README.md) | **中文**

# burrow-qr

把 frp / SSH 连接配置生成成二维码，手机端扫码即可建立连接——免去手敲
`frpsHost / frpsPort / visitee / token / secretKey / 用户名 / 密钥` 这些又长又容易抄错的字段。

- **服务端**：一个零依赖的小工具（本仓库），在你的服务器或本机上跑，吐出一张二维码。
- **客户端**：Burrow iOS app 的「扫码导入」一扫，整条连接就建好了。

```
┌─────────────────────┐         扫码          ┌──────────────────┐
│  服务器 / 本机        │   burrow://i1/...    │   手机 (Burrow)   │
│  frpc.toml ─▶ burrow-qr ──▶ [二维码] ─────▶  扫 ─▶ 预览 ─▶ 建连接 │
└─────────────────────┘                       └──────────────────┘
```

## 为什么

frp 反向代理一条连接要填一堆参数，其中 `token`、`secretKey` 是长随机串，肉眼抄写极易错。
`burrow-qr` 直接读你的 `frpc.toml`，把这些值打包成二维码，手机一扫就好。

## 安装

### 方式一：一行脚本（推荐，无需 Go）

```sh
curl -fsSL https://raw.githubusercontent.com/FreezingCC/burrow-qr/main/install.sh | sh
```

自动识别平台、下载对应预编译二进制到 `/usr/local/bin`（可用 `BINDIR=~/bin` 改路径）。

### 方式二：`go install`（需要 Go 1.24+）

```sh
go install github.com/FreezingCC/burrow-qr@latest
```

### 方式三：下载预编译二进制

去 [Releases](https://github.com/FreezingCC/burrow-qr/releases) 下对应平台的
`burrow-qr-<os>-<arch>`，`chmod +x` 后丢进 PATH 即可。支持 linux / macOS / windows，amd64 / arm64。

## 快速上手

最省事的用法——直接喂 `frpc.toml`：

```sh
# 在跑着 frpc 的服务器上：
burrow-qr from-frpc --proxy ssh \
  --user deploy --auth private_key --private-key-file ~/.ssh/id_ed25519
```

`from-frpc` 会自动从 `frpc.toml` 读出 `serverAddr / serverPort / auth.token` 和
指定 proxy 的 `secretKey`；你只需补上 SSH 登录信息（这些不在 frpc.toml 里）。
配置路径**自动定位**——依次看运行中 frpc 进程的 `-c` 参数、systemd unit、常见路径，
也可 `--config <路径>` 指定。终端会直接画出二维码，用手机扫即可。

> 💡 推荐给手机单独建一把 **ed25519** 密钥（体积小，二维码稀疏好扫，可单独撤销，
> 不暴露你的主力 key）：`ssh-keygen -t ed25519 -f ~/.ssh/burrow_phone`，把
> `~/.ssh/burrow_phone.pub` 加进目标机的 `authorized_keys`，再用 `--private-key-file ~/.ssh/burrow_phone`。

## 用法

三个子命令：

```sh
burrow-qr from-frpc [flags]   # 读 frpc.toml 自动填 frp 值（最省事）
burrow-qr frp       [flags]   # 手动填 frp 值
burrow-qr direct    [flags]   # 直连 SSH（非 frp）
```

### 手动 frp

```sh
burrow-qr frp \
  --name "家里开发机" --user deploy --auth password --password 'p@ss' \
  --frps-host vps.example.com --frps-port 7000 --visitee home-ssh \
  --frp-token TOKEN --frp-sk SECRETKEY
```

### 直连

```sh
burrow-qr direct \
  --name "局域网" --user root --auth private_key \
  --host 192.168.1.10 --port 22 --private-key-file ~/.ssh/id_ed25519
```

### 常用 flags

| flag | 说明 |
|---|---|
| `--name` | 连接显示名（`from-frpc` 下默认用 proxy 名）|
| `--user` | SSH 用户名 |
| `--auth` | `password` \| `private_key`（默认 `password`）|
| `--password` / `--private-key-file` / `--passphrase` | SSH 凭证 |
| `--no-secrets` | 不写入任何密钥，只导出骨架（团队共享模板）|
| `--png FILE` | 额外输出 PNG（私钥等大 payload 建议用图片）|
| `--ec L\|M\|Q\|H` | 纠错级别（默认 `M`）|
| `--invert` | 深色背景终端反色 |
| `--print-url` | 同时打印 `burrow://` 原文（含密钥，注意 scrollback）|

`from-frpc` 专属：`--config <路径>`（留空=自动定位）、`--proxy <stcp proxy 名>`。

## ⚠️ 安全

- **默认二维码包含登录密钥**（密码 / 私钥 / frp token / sk）——这正是它省事的地方，但也意味着：
  - 只在你信任的环境展示与扫描；
  - **不要**拍照转发、截图外传、长期留存这张码 / PNG；用完即清。
- 私钥优先 ed25519，且建议给手机用**专用、可撤销**的密钥。
- 分享非敏感模板用 `--no-secrets`。
- Burrow 客户端扫码后会**先预览再确认**，不会静默创建连接。

## 二维码内容格式

二维码里是一个自定义 URL：

```
burrow://i1/<base64url( raw-DEFLATE( utf8(JSON) ) )>
```

- `i1` = 导入格式 v1，已压缩；`i0` = 未压缩兜底，客户端两者都认。
- raw DEFLATE（RFC 1951），与 Apple `Compression(.zlib)` 互通。
- JSON schema 见 [`internal/payload/payload.go`](internal/payload/payload.go)。

格式是公开的——任何客户端都能照此实现扫码导入。

## 从源码构建

```sh
git clone https://github.com/FreezingCC/burrow-qr
cd burrow-qr
go build -o burrow-qr .   # 依赖已 vendor，离线可编
go test ./...
```

## License

[MIT](LICENSE)
