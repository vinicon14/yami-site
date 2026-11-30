//go:build !windows

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "O instalador do YAMI OS é um programa para Windows.")
	os.Exit(1)
}
