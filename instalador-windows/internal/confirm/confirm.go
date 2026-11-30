package confirm

import "strings"

// Accepted exige as duas travas: a caixa marcada e a frase exata.
// Apagar um disco é irreversível; uma das duas sozinha não libera a gravação.
func Accepted(checked bool, typed string) bool {
	return checked && strings.TrimSpace(typed) == "APAGAR"
}
