//go:build linux

package storage

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func documentsCandidates() []string {
	return candidatesFor(xdgDocumentsDir, os.UserHomeDir)
}

func candidatesFor(xdg func() (string, error), home func() (string, error)) []string {
	var dirs []string

	if dir, err := xdg(); err == nil {
		dirs = appendUnique(dirs, dir)
	}
	if dir, err := home(); err == nil {
		dirs = appendUnique(dirs, filepath.Join(dir, "Documents"))
	}

	return dirs
}

func xdgDocumentsDir() (string, error) {
	out, err := exec.Command("xdg-user-dir", "DOCUMENTS").Output()
	if err != nil {
		return "", err
	}

	dir := strings.TrimSpace(string(out))
	// xdg-user-dir без настроенного значения возвращает домашнюю папку.
	if dir == "" {
		return "", errors.New("xdg-user-dir не вернул путь")
	}
	if home, herr := os.UserHomeDir(); herr == nil && dir == home {
		return "", errors.New("папка «Документы» не настроена в XDG user dirs")
	}

	return dir, nil
}
