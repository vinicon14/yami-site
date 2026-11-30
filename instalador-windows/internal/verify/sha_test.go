package verify

import (
	"strings"
	"testing"
)

func TestSumKnown(t *testing.T) {
	sum, err := Sum(strings.NewReader("abc"))
	if err != nil {
		t.Fatal(err)
	}
	const want = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if sum != want {
		t.Fatalf("sum = %s", sum)
	}
	if !Equal(strings.ToUpper(want), "  "+want+"\n") {
		t.Fatal("Equal deveria ignorar caixa e espaço")
	}
	if Equal(want, "00") || Equal("xyz", want) {
		t.Fatal("hash curto ou inválido não pode bater")
	}
}

func TestNormalize(t *testing.T) {
	if _, err := Normalize("zz"); err == nil {
		t.Fatal("esperava erro")
	}
	got, err := Normalize("AA")
	if err == nil {
		t.Fatalf("got %s", got)
	}
}
