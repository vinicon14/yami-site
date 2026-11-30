package theme

import "testing"

func TestBGRMatchesSitePalette(t *testing.T) {
	cases := []struct {
		hex  string
		want uint32
	}{
		{Canvas, 0x0020120B},
		{Accent, 0x00EED322},
		{Logo, 0x00FF6C7C},
		{OnAccent, 0x00181006},
		{Warning, 0x001294FF},
		{Danger, 0x003B2FFD},
		{Muted, 0x00B0978B},
	}
	for _, tc := range cases {
		got, err := BGR(tc.hex)
		if err != nil {
			t.Fatal(err)
		}
		if got != tc.want {
			t.Fatalf("%s = %#08x, want %#08x", tc.hex, got, tc.want)
		}
	}
	if _, err := BGR("#xyz"); err == nil {
		t.Fatal("esperava erro")
	}
}
