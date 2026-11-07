package storage

import (
	"errors"
	"testing"
)

func TestCandidatesPreferKnownFolder(t *testing.T) {
	dirs := candidatesFor(
		func(string) string { return "" },
		func() (string, error) { return `C:\Users\dev`, nil },
		func() (string, error) { return `C:\Users\dev\OneDrive\Documents`, nil },
		func(string) bool { return true },
	)

	want := []string{`C:\Users\dev\OneDrive\Documents`, `C:\Users\dev\Documents`}
	if len(dirs) != len(want) {
		t.Fatalf("получено %v, ожидалось %v", dirs, want)
	}
	for i := range want {
		if dirs[i] != want[i] {
			t.Fatalf("путь %d = %q, ожидался %q (все: %v)", i, dirs[i], want[i], dirs)
		}
	}
}

func TestCandidatesAddExistingOneDriveFolder(t *testing.T) {
	dirs := candidatesFor(
		func(env string) string {
			if env == "OneDrive" {
				return `C:\Users\dev\OneDrive`
			}
			return ""
		},
		func() (string, error) { return `C:\Users\dev`, nil },
		func() (string, error) { return "", errors.New("Known Folder API недоступна") },
		func(string) bool { return true },
	)

	want := `C:\Users\dev\OneDrive\Documents`
	if len(dirs) == 0 || dirs[0] != want {
		t.Fatalf("получено %v, первым ожидался %q", dirs, want)
	}
}

func TestCandidatesSkipMissingOneDriveFolder(t *testing.T) {
	dirs := candidatesFor(
		func(env string) string {
			if env == "OneDrive" {
				return `C:\Users\dev\OneDrive`
			}
			return ""
		},
		func() (string, error) { return `C:\Users\dev`, nil },
		func() (string, error) { return "", errors.New("нет") },
		func(string) bool { return false },
	)

	for _, dir := range dirs {
		if dir == `C:\Users\dev\OneDrive\Documents` {
			t.Fatalf("несуществующая папка OneDrive попала в список: %v", dirs)
		}
	}
}

func TestCandidatesFallBackToUserProfile(t *testing.T) {
	dirs := candidatesFor(
		func(string) string { return "" },
		func() (string, error) { return `C:\Users\dev`, nil },
		func() (string, error) { return "", errors.New("нет") },
		func(string) bool { return false },
	)

	if len(dirs) != 1 || dirs[0] != `C:\Users\dev\Documents` {
		t.Fatalf("получено %v, ожидался только %%USERPROFILE%%\\Documents", dirs)
	}
}
