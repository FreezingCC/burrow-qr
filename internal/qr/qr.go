// Package qr renders a string into a scannable QR code, either as half-block
// text for a terminal (scan it straight off your SSH session) or as a PNG file.
package qr

import (
	"fmt"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
)

// Level is the QR error-correction level.
type Level = qrcode.RecoveryLevel

// ParseLevel maps the conventional L/M/Q/H letters to go-qrcode levels.
// Empty defaults to M (15%), a good density/robustness balance.
func ParseLevel(s string) (Level, error) {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "", "M":
		return qrcode.Medium, nil
	case "L":
		return qrcode.Low, nil
	case "Q":
		return qrcode.High, nil
	case "H":
		return qrcode.Highest, nil
	default:
		return qrcode.Medium, fmt.Errorf("unknown EC level %q (use L|M|Q|H)", s)
	}
}

// Terminal renders content as a half-block ASCII/Unicode QR.
//
// invert flips foreground/background. The default (invert=false) draws dark
// modules and scans cleanly on light-background terminals; pass invert=true on
// dark-background terminals, or use a PNG for a guaranteed result.
func Terminal(content string, level Level, invert bool) (string, error) {
	q, err := qrcode.New(content, level)
	if err != nil {
		return "", err
	}
	return q.ToSmallString(invert), nil
}

// WritePNG writes a QR PNG of the given pixel size to path.
func WritePNG(content string, level Level, size int, path string) error {
	return qrcode.WriteFile(content, level, size, path)
}
