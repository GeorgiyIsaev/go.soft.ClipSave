package logging

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// configEnvVar — переменная окружения, из которой os.UserConfigDir берёт папку.
func configEnvVar() string {
	if runtime.GOOS == "windows" {
		return "AppData"
	}
	return "XDG_CONFIG_HOME"
}

func TestWriterRotatesWhenLimitReached(t *testing.T) {
	dir := t.TempDir()
	const max = 256
	line := strings.Repeat("a", 63) + "\n"

	w, err := newFileWriter(dir, max)
	if err != nil {
		t.Fatalf("newFileWriter: %v", err)
	}
	t.Cleanup(func() { _ = w.Close() })

	for i := 0; i < 20; i++ {
		if _, err := w.Write([]byte(line)); err != nil {
			t.Fatalf("запись %d: %v", i, err)
		}
	}

	main := filepath.Join(dir, logFileName)
	backup := main + backupSuffix

	for _, path := range []string{main, backup} {
		fi, err := os.Stat(path)
		if err != nil {
			t.Fatalf("%s не создан: %v", path, err)
		}
		if fi.Size() > max {
			t.Fatalf("%s занимает %d байт, предел %d", path, fi.Size(), max)
		}
	}

	// Ротация перезаписывает единственный архив: файлов ровно два.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("в папке %d файлов, ожидалось 2", len(entries))
	}
}

func TestWriterKeepsWritingAfterRotation(t *testing.T) {
	dir := t.TempDir()
	w, err := newFileWriter(dir, 64)
	if err != nil {
		t.Fatalf("newFileWriter: %v", err)
	}
	t.Cleanup(func() { _ = w.Close() })

	for i := 0; i < 5; i++ {
		if _, err := w.Write([]byte("строка лога\n")); err != nil {
			t.Fatalf("запись %d: %v", i, err)
		}
	}

	data, err := os.ReadFile(filepath.Join(dir, logFileName))
	if err != nil {
		t.Fatalf("read %s: %v", logFileName, err)
	}
	if !strings.Contains(string(data), "строка лога") {
		t.Fatalf("в свежем логе нет последней записи: %q", data)
	}
}

func TestNewWritesToConfigDir(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(configEnvVar(), dir)

	logger, closer := New()
	defer closer.Close()
	logger.Print("проверка лога")

	data, err := os.ReadFile(filepath.Join(dir, "ClipSave", logFileName))
	if err != nil {
		t.Fatalf("файл лога не создан: %v", err)
	}
	if !strings.Contains(string(data), "проверка лога") {
		t.Fatalf("в логе нет записи: %q", data)
	}
}

func TestNewFallsBackWhenConfigDirUnavailable(t *testing.T) {
	// На месте папки конфигурации лежит файл — создать папку лога нельзя.
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatalf("подготовка файла: %v", err)
	}
	t.Setenv(configEnvVar(), filepath.Join(blocker, "nested"))

	logger, closer := New()
	defer closer.Close()
	logger.Print("только stderr")

	if _, err := os.Stat(filepath.Join(blocker, "nested", "ClipSave", logFileName)); err == nil {
		t.Fatal("файл лога создан, хотя папка недоступна")
	}
}
