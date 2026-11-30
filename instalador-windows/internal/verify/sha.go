package verify

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"strings"
)

func New() hash.Hash { return sha256.New() }

func Sum(r io.Reader) (string, error) {
	h := sha256.New()
	if _, err := io.Copy(h, r); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func Normalize(value string) (string, error) {
	v := strings.ToLower(strings.TrimSpace(value))
	if len(v) != 64 {
		return "", fmt.Errorf("sha256 precisa ter 64 caracteres")
	}
	if _, err := hex.DecodeString(v); err != nil {
		return "", fmt.Errorf("sha256 inválido")
	}
	return v, nil
}

func Equal(got, want string) bool {
	g, errG := Normalize(got)
	w, errW := Normalize(want)
	if errG != nil || errW != nil {
		return false
	}
	return g == w
}
