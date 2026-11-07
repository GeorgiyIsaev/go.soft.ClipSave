package saver

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFileName(t *testing.T) {
	at := time.Date(2026, 11, 6, 14, 30, 45, 123_000_000, time.Local)

	if got, want := fileName(at), "2026-11-06_14-30-45-123.txt"; got != want {
		t.Fatalf("fileName() = %q, want %q", got, want)
	}
}

func TestWriteFileKeepsBothPressesWithSameText(t *testing.T) {
	s := testSaver(t)

	first, err := s.writeFile("привет")
	if err != nil {
		t.Fatalf("first write: %v", err)
	}
	second, err := s.writeFile("привет")
	if err != nil {
		t.Fatalf("second write: %v", err)
	}

	if first == second {
		t.Fatalf("both presses wrote the same file %q", first)
	}

	for _, name := range []string{first, second} {
		data, err := os.ReadFile(filepath.Join(s.dir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if string(data) != "привет" {
			t.Fatalf("%s contains %q, want %q", name, data, "привет")
		}
	}
}

func TestLoopSavesEveryTriggeredPress(t *testing.T) {
	s := testSaver(t)
	s.delay = 0
	s.read = func() (string, bool, error) { return "текст", true, nil }
	s.Start()

	s.Trigger()
	s.Trigger()
	s.Stop()

	entries, err := os.ReadDir(s.dir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("получено %d файлов, ожидалось 2", len(entries))
	}
}

func TestEmptyClipboardCreatesNoFile(t *testing.T) {
	s := testSaver(t)
	s.delay = 0
	s.read = func() (string, bool, error) { return "", false, nil }
	s.Start()

	s.Trigger()
	s.Stop()

	entries, err := os.ReadDir(s.dir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("получено %d файлов, ожидалось 0", len(entries))
	}
}

func TestWriteFileRecreatesDeletedDir(t *testing.T) {
	s := testSaver(t)
	if err := os.RemoveAll(s.dir); err != nil {
		t.Fatalf("удаление папки: %v", err)
	}

	name, err := s.writeFile("после удаления")
	if err != nil {
		t.Fatalf("writeFile: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(s.dir, name))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	if string(data) != "после удаления" {
		t.Fatalf("%s содержит %q", name, data)
	}
}

func TestWriteFileRetriesAfterDirRemoval(t *testing.T) {
	s := testSaver(t)
	ensureCalls := 0
	s.ensure = func(dir string) error {
		ensureCalls++
		return os.MkdirAll(dir, 0o755)
	}

	if err := os.RemoveAll(s.dir); err != nil {
		t.Fatalf("удаление папки: %v", err)
	}
	if _, err := s.writeFile("первый"); err != nil {
		t.Fatalf("writeFile: %v", err)
	}
	if ensureCalls != 1 {
		t.Fatalf("ensure вызван %d раз, ожидался 1", ensureCalls)
	}

	if err := os.RemoveAll(s.dir); err != nil {
		t.Fatalf("удаление папки: %v", err)
	}
	if _, err := s.writeFile("второй"); err != nil {
		t.Fatalf("writeFile после удаления: %v", err)
	}
	if ensureCalls != 2 {
		t.Fatalf("ensure вызван %d раз, ожидалось 2", ensureCalls)
	}
}

func TestWriteFileFailsWhenPathIsFile(t *testing.T) {
	s := testSaver(t)
	if err := os.RemoveAll(s.dir); err != nil {
		t.Fatalf("удаление папки: %v", err)
	}
	if err := os.WriteFile(s.dir, []byte("не папка"), 0o644); err != nil {
		t.Fatalf("подготовка файла: %v", err)
	}

	if _, err := s.writeFile("текст"); err == nil {
		t.Fatal("writeFile не вернул ошибку, хотя папку заменили файлом")
	}
}

func testSaver(t *testing.T) *Saver {
	t.Helper()

	return New(t.TempDir(), log.New(io.Discard, "", 0))
}
