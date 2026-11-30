package confirm

import (
	"strings"
	"unicode"

	"github.com/vinicon14/yami-site/instalador-windows/internal/diskfilter"
)

// Accepted exige a caixa, a palavra APAGAR e o tamanho, a letra ou o nome
// do disco que está na tela.
func Accepted(checked bool, phrase, identity string, disk diskfilter.Facts) bool {
	return checked && strings.TrimSpace(phrase) == "APAGAR" && identityMatches(identity, disk)
}

func identityMatches(typed string, disk diskfilter.Facts) bool {
	n := norm(typed)
	if n == "" {
		return false
	}
	if n == norm(disk.Model) {
		return true
	}
	shown := diskfilter.FormatBytes(disk.SizeBytes)
	for _, token := range sizeTokens(shown) {
		if n == norm(token) {
			return true
		}
	}
	for _, vol := range disk.Volumes {
		letter := norm(strings.TrimRight(vol.Letter, `:\`))
		if letter != "" && (n == letter || n == letter+":") {
			return true
		}
		if label := norm(vol.Label); label != "" && n == label {
			return true
		}
	}
	return false
}

func sizeTokens(shown string) []string {
	dot := strings.ReplaceAll(shown, ",", ".")
	short := strings.ReplaceAll(shown, ",0 ", " ")
	shortDot := strings.ReplaceAll(short, ",", ".")
	number := strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(shown, "GB"), "TB"))
	number = strings.TrimSuffix(number, "MB")
	return []string{shown, dot, short, shortDot, strings.TrimSpace(number), strings.ReplaceAll(strings.TrimSpace(number), ",0", "")}
}

func norm(s string) string {
	var b strings.Builder
	prevSpace := false
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		if unicode.IsSpace(r) {
			if !prevSpace && b.Len() > 0 {
				b.WriteByte(' ')
				prevSpace = true
			}
			continue
		}
		prevSpace = false
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String())
}
