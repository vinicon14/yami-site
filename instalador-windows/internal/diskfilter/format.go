package diskfilter

import (
	"strconv"
	"strings"
)

func FormatBytes(n uint64) string {
	units := []struct {
		size uint64
		name string
		dec  int
	}{
		{1 << 40, "TB", 1},
		{1 << 30, "GB", 1},
		{1 << 20, "MB", 0},
		{1 << 10, "KB", 0},
	}
	for _, u := range units {
		if n >= u.size {
			value := float64(n) / float64(u.size)
			s := strconv.FormatFloat(value, 'f', u.dec, 64)
			return strings.ReplaceAll(s, ".", ",") + " " + u.name
		}
	}
	return strconv.FormatUint(n, 10) + " bytes"
}
