**English** | [中文](README.zh-CN.md)

# burrow-qr

Turn an frp / SSH connection config into a QR code, then scan it with your phone
to set up the connection — no more hand-typing long, error-prone fields like
`frpsHost / frpsPort / visitee / token / secretKey / username / key`.

- **Server side**: a tiny, zero-dependency tool (this repo) you run on your server
  or laptop; it prints a QR code.
- **Client side**: the Burrow iOS app's "Scan to Import" reads it and builds the
  whole connection in one shot.

```
┌──────────────────────┐         scan          ┌──────────────────┐
│  server / laptop      │   burrow://i1/...    │   phone (Burrow)  │
│  frpc.toml ─▶ burrow-qr ──▶ [QR code] ──────▶ scan ─▶ preview ─▶ add │
└──────────────────────┘                       └──────────────────┘
```

## Why

An frp reverse-proxy connection needs a pile of parameters, and `token` /
`secretKey` are long random strings that are painful to copy by hand. `burrow-qr`
reads your `frpc.toml` directly, packs those values into a QR code, and your phone
just scans it.

## Install

### Option 1 — one-line script (recommended, no Go required)

```sh
curl -fsSL https://raw.githubusercontent.com/FreezingCC/burrow-qr/main/install.sh | sh
```

Detects your platform, downloads the matching prebuilt binary into `/usr/local/bin`
(override with `BINDIR=~/bin`).

### Option 2 — `go install` (Go 1.24+)

```sh
go install github.com/FreezingCC/burrow-qr@latest
```

### Option 3 — download a prebuilt binary

Grab `burrow-qr-<os>-<arch>` for your platform from
[Releases](https://github.com/FreezingCC/burrow-qr/releases), `chmod +x`, and put
it on your PATH. linux / macOS / windows, amd64 / arm64.

## Quick start

The easiest path — feed it your `frpc.toml`:

```sh
# On the box that runs frpc:
burrow-qr from-frpc --proxy ssh \
  --user deploy --auth private_key --private-key-file ~/.ssh/id_ed25519
```

`from-frpc` auto-reads `serverAddr / serverPort / auth.token` and the chosen
proxy's `secretKey` from your `frpc.toml`; you only supply the SSH login (which
isn't in `frpc.toml`). The config is **auto-located** — it inspects the running
frpc process's `-c` arg, then the systemd unit, then common paths — or pass
`--config <path>`. A QR code is drawn right in the terminal — scan it with your phone.

> 💡 Use a dedicated **ed25519** key for the phone (small, so the QR stays sparse
> and easy to scan; independently revocable; doesn't expose your main key):
> `ssh-keygen -t ed25519 -f ~/.ssh/burrow_phone`, add `~/.ssh/burrow_phone.pub` to
> the target's `authorized_keys`, then pass `--private-key-file ~/.ssh/burrow_phone`.

## Usage

Three subcommands:

```sh
burrow-qr from-frpc [flags]   # read frpc.toml, auto-fill frp values (easiest)
burrow-qr frp       [flags]   # fill frp values by hand
burrow-qr direct    [flags]   # direct SSH (no frp)
```

### Manual frp

```sh
burrow-qr frp \
  --name "Home dev box" --user deploy --auth password --password 'p@ss' \
  --frps-host vps.example.com --frps-port 7000 --visitee home-ssh \
  --frp-token TOKEN --frp-sk SECRETKEY
```

### Direct

```sh
burrow-qr direct \
  --name "LAN" --user root --auth private_key \
  --host 192.168.1.10 --port 22 --private-key-file ~/.ssh/id_ed25519
```

### Common flags

| flag | meaning |
|---|---|
| `--name` | display name (defaults to the proxy name under `from-frpc`) |
| `--user` | SSH username |
| `--auth` | `password` \| `private_key` (default `password`) |
| `--password` / `--private-key-file` / `--passphrase` | SSH credential |
| `--no-secrets` | embed no secrets, export a skeleton only (team templates) |
| `--png FILE` | also write a PNG (use this for large payloads like private keys) |
| `--ec L\|M\|Q\|H` | error-correction level (default `M`) |
| `--invert` | invert colors for dark-background terminals |
| `--print-url` | also print the raw `burrow://` string (contains secrets — mind scrollback) |

`from-frpc` only: `--config <path>` (auto-located if omitted), `--proxy <stcp proxy name>`.

## ⚠️ Security

- **By default the QR contains login secrets** (password / private key / frp token /
  sk) — that's what makes it convenient, but it also means:
  - only show and scan it in an environment you trust;
  - **don't** photograph, screenshot-and-forward, or keep the QR / PNG around — wipe it when done.
- Prefer ed25519 keys, and prefer a **dedicated, revocable** key for the phone.
- Use `--no-secrets` to share a non-sensitive template.
- The Burrow client **previews and asks for confirmation** before creating a
  connection — it never imports silently.

## QR payload format

The QR holds a custom URL:

```
burrow://i1/<base64url( raw-DEFLATE( utf8(JSON) ) )>
```

- `i1` = import format v1, compressed; `i0` = uncompressed fallback. Clients accept both.
- raw DEFLATE (RFC 1951), interoperable with Apple's `Compression(.zlib)`.
- JSON schema: see [`internal/payload/payload.go`](internal/payload/payload.go).

The format is open — any client can implement scan-to-import against it.

## Build from source

```sh
git clone https://github.com/FreezingCC/burrow-qr
cd burrow-qr
go build -o burrow-qr .   # deps are vendored, builds offline
go test ./...
```

## License

[MIT](LICENSE)
