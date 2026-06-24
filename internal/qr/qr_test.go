package qr

import (
	"os"
	"path/filepath"
	"testing"

	qrcode "github.com/skip2/go-qrcode"
)

func TestParseLevel(t *testing.T) {
	cases := map[string]qrcode.RecoveryLevel{
		"":  qrcode.Medium,
		"m": qrcode.Medium,
		"L": qrcode.Low,
		"q": qrcode.High,
		"H": qrcode.Highest,
	}
	for in, want := range cases {
		got, err := ParseLevel(in)
		if err != nil {
			t.Fatalf("ParseLevel(%q): %v", in, err)
		}
		if got != want {
			t.Errorf("ParseLevel(%q) = %v, want %v", in, got, want)
		}
	}
	if _, err := ParseLevel("z"); err == nil {
		t.Error("expected error for bogus level")
	}
}

func TestTerminalNonEmpty(t *testing.T) {
	s, err := Terminal("burrow://i1/abcDEF123", qrcode.Medium, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(s) < 32 {
		t.Fatalf("terminal QR suspiciously short: %d bytes", len(s))
	}
}

func TestWritePNG(t *testing.T) {
	p := filepath.Join(t.TempDir(), "q.png")
	if err := WritePNG("burrow://i1/abcDEF123", qrcode.Medium, 256, p); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Size() == 0 {
		t.Fatal("PNG file is empty")
	}
}
