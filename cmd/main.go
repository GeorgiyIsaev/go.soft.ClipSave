//go:generate go run github.com/akavel/rsrc@latest -arch amd64 -ico ../assets/icon.ico -o rsrc_windows_amd64.syso
//go:generate go run github.com/akavel/rsrc@latest -arch arm64 -ico ../assets/icon.ico -o rsrc_windows_arm64.syso
package main

import (
	"log"
	"os"

	"go.soft.ClipSave/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Printf("clipsave: %v", err)
		os.Exit(1)
	}
}
