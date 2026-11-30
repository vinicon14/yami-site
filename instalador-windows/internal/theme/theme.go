// Cores oficiais do site (app/globals.css). COLORREF do Windows é 0x00BBGGRR.
package theme

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	Canvas     = "#0b1220"
	Frame      = "#060914"
	Surface    = "#121a2b"
	Raised     = "#182236"
	Accent     = "#22d3ee"
	AccentText = "#67e8f9"
	OnAccent   = "#061018"
	Logo       = "#7c6cff"
	Success    = "#31cf76"
	Warning    = "#ff9412"
	Danger     = "#fd2f3b"
	Ink        = "#ffffff"
	Muted      = "#8b97b0"
	Line       = "#2a3650"
)

func BGR(hex string) (uint32, error) {
	h := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(h) != 6 {
		return 0, fmt.Errorf("cor %q", hex)
	}
	n, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return 0, err
	}
	r := uint32((n >> 16) & 0xFF)
	g := uint32((n >> 8) & 0xFF)
	b := uint32(n & 0xFF)
	return (b << 16) | (g << 8) | r, nil
}

func MustBGR(hex string) uint32 {
	v, err := BGR(hex)
	if err != nil {
		panic(err)
	}
	return v
}
