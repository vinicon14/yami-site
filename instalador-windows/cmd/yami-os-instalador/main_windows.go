//go:build windows

package main

import (
	"os"

	"github.com/vinicon14/yami-site/instalador-windows/internal/engine"
	"github.com/vinicon14/yami-site/instalador-windows/internal/ui"
)

func main() {
	if len(os.Args) >= 3 && os.Args[1] == "--gravar" {
		os.Exit(engine.Run(os.Args[2]))
	}
	if err := ui.Run(); err != nil {
		os.Exit(1)
	}
}
