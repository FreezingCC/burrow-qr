package frpc

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Discover tries to locate the active frpc config without the user naming a path.
//
// In order of reliability:
//  1. the -c/--config argument of a running frpc process (what frpc actually uses);
//  2. the systemd unit's ExecStart;
//  3. common on-disk locations.
//
// Geared for Linux servers (where frpc usually runs); degrades gracefully
// elsewhere. Returns an error telling the user to pass --config if nothing fits.
func Discover() (string, error) {
	if p := fromRunningProcess(); p != "" {
		return p, nil
	}
	if p := fromSystemd(); p != "" {
		return p, nil
	}
	if p := firstExisting(commonPaths()); p != "" {
		return p, nil
	}
	return "", fmt.Errorf("无法自动定位 frpc 配置，请用 --config <路径> 指定")
}

// parseConfigArg pulls the value of -c / --config out of a command-line field list.
// Handles "-c path", "--config path", "-c=path", "--config=path".
func parseConfigArg(fields []string) string {
	for i, f := range fields {
		switch {
		case f == "-c" || f == "--config":
			if i+1 < len(fields) {
				return fields[i+1]
			}
		case strings.HasPrefix(f, "-c="):
			return strings.TrimPrefix(f, "-c=")
		case strings.HasPrefix(f, "--config="):
			return strings.TrimPrefix(f, "--config=")
		}
	}
	return ""
}

// looksLikeFrpc reports whether a command line invokes the frpc binary. Only the
// executable (field 0) is checked, so "frps" (server) and "grep frpc" don't match.
func looksLikeFrpc(fields []string) bool {
	if len(fields) == 0 {
		return false
	}
	exe := fields[0]
	if i := strings.LastIndexByte(exe, '/'); i >= 0 {
		exe = exe[i+1:]
	}
	return exe == "frpc"
}

// extractFromPS scans `ps` output for a running frpc and returns its config path.
func extractFromPS(psOutput string) string {
	for _, line := range strings.Split(psOutput, "\n") {
		fields := strings.Fields(line)
		if !looksLikeFrpc(fields) {
			continue
		}
		if c := parseConfigArg(fields); c != "" {
			return c
		}
	}
	return ""
}

// extractFromSystemd parses a config path out of `systemctl show -p ExecStart`
// (the "{ ... argv[]=... ; ... }" form) or a plain "ExecStart=..." line.
func extractFromSystemd(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, "argv[]="); i >= 0 {
		s = s[i+len("argv[]="):]
		if j := strings.Index(s, " ; "); j >= 0 {
			s = s[:j]
		}
	} else if i := strings.Index(s, "ExecStart="); i >= 0 {
		s = s[i+len("ExecStart="):]
		if j := strings.IndexByte(s, '\n'); j >= 0 {
			s = s[:j]
		}
	}
	return parseConfigArg(strings.Fields(s))
}

func fromRunningProcess() string {
	out, err := exec.Command("ps", "-eo", "args=").Output()
	if err != nil {
		// BSD/macOS fallback
		if out, err = exec.Command("ps", "ax", "-o", "command=").Output(); err != nil {
			return ""
		}
	}
	return extractFromPS(string(out))
}

func fromSystemd() string {
	out, err := exec.Command("systemctl", "show", "-p", "ExecStart", "--value", "frpc").Output()
	if err != nil {
		return ""
	}
	return extractFromSystemd(string(out))
}

func commonPaths() []string {
	home, _ := os.UserHomeDir()
	return []string{
		"/etc/frp/frpc.toml",
		"/etc/frp/frpc.ini",
		"/usr/local/etc/frp/frpc.toml",
		filepath.Join(home, "frp", "frpc.toml"),
		filepath.Join(home, ".config", "frp", "frpc.toml"),
	}
}

func firstExisting(paths []string) string {
	for _, p := range paths {
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			return p
		}
	}
	return ""
}
