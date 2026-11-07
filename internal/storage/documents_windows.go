//go:build windows

package storage

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

func documentsCandidates() []string {
	return candidatesFor(os.Getenv, os.UserHomeDir, knownFolderDocuments, isDir)
}

func knownFolderDocuments() (string, error) {
	return windows.KnownFolderPath(windows.FOLDERID_Documents, 0)
}

func candidatesFor(
	getenv func(string) string,
	home func() (string, error),
	knownFolder func() (string, error),
	isDir func(string) bool,
) []string {
	var dirs []string

	if dir, err := knownFolder(); err == nil {
		dirs = appendUnique(dirs, dir)
	}

	for _, env := range []string{"OneDrive", "OneDriveConsumer", "OneDriveCommercial"} {
		base := getenv(env)
		if base == "" {
			continue
		}
		if dir := filepath.Join(base, "Documents"); isDir(dir) {
			dirs = appendUnique(dirs, dir)
		}
	}

	if dir, err := home(); err == nil {
		dirs = appendUnique(dirs, filepath.Join(dir, "Documents"))
	}

	return dirs
}

func isDir(dir string) bool {
	fi, err := os.Stat(dir)
	return err == nil && fi.IsDir()
}
