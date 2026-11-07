package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnsureCreatesNestedDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Документы", "ClipSave")

	if err := Ensure(dir); err != nil {
		t.Fatalf("Ensure: %v", err)
	}

	fi, err := os.Stat(dir)
	if err != nil || !fi.IsDir() {
		t.Fatalf("папка %s не создана: %v", dir, err)
	}

	// Повторный вызов не должен быть ошибкой.
	if err = Ensure(dir); err != nil {
		t.Fatalf("повторный Ensure: %v", err)
	}
}

func TestEnsureFailsWhenPathIsFile(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, clipDirName)

	if err := os.WriteFile(dir, []byte("не папка"), 0o644); err != nil {
		t.Fatalf("подготовка файла: %v", err)
	}

	if err := Ensure(dir); err == nil {
		t.Fatal("Ensure не вернул ошибку, хотя на месте папки лежит файл")
	}
}

func TestDocumentsCandidatesAreUnique(t *testing.T) {
	dirs := documentsCandidates()
	if len(dirs) == 0 {
		t.Fatal("documentsCandidates вернул пустой список")
	}

	seen := make(map[string]bool, len(dirs))
	for _, dir := range dirs {
		if dir == "" || !filepath.IsAbs(dir) {
			t.Fatalf("некорректный путь %q", dir)
		}
		key := strings.ToLower(dir)
		if seen[key] {
			t.Fatalf("путь %q повторяется", dir)
		}
		seen[key] = true
	}
}

func TestAppendUnique(t *testing.T) {
	dirs := appendUnique(nil, "/Users/dev/Documents")
	dirs = appendUnique(dirs, "/Users/dev/Documents")
	dirs = appendUnique(dirs, "")
	dirs = appendUnique(dirs, "/Users/dev/Documents/")

	if len(dirs) != 1 {
		t.Fatalf("получено %v, ожидался один путь", dirs)
	}
}
