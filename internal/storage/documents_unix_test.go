//go:build linux

package storage

import (
	"errors"
	"testing"
)

func TestUnixCandidatesPreferXDG(t *testing.T) {
	dirs := candidatesFor(
		func() (string, error) { return "/home/dev/Документы", nil },
		func() (string, error) { return "/home/dev", nil },
	)

	if len(dirs) != 2 || dirs[0] != "/home/dev/Документы" || dirs[1] != "/home/dev/Documents" {
		t.Fatalf("получено %v, ожидалось [/home/dev/Документы /home/dev/Documents]", dirs)
	}
}

func TestUnixCandidatesWithoutXDG(t *testing.T) {
	dirs := candidatesFor(
		func() (string, error) { return "", errors.New("xdg-user-dir не найден") },
		func() (string, error) { return "/home/dev", nil },
	)

	if len(dirs) != 1 || dirs[0] != "/home/dev/Documents" {
		t.Fatalf("получено %v, ожидался только ~/Documents", dirs)
	}
}

func TestUnixCandidatesDropDuplicates(t *testing.T) {
	dirs := candidatesFor(
		func() (string, error) { return "/home/dev/Documents", nil },
		func() (string, error) { return "/home/dev", nil },
	)

	if len(dirs) != 1 {
		t.Fatalf("получено %v, ожидался один путь", dirs)
	}
}
