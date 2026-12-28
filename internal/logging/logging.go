package logging

import (
	"errors"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sync"
)

const (
	logFileName  = "clipsave.log"
	backupSuffix = ".1"
	maxLogSize   = 128 << 10
)

func New() (*log.Logger, io.Closer) {
	out := io.Writer(os.Stderr)
	var closer io.Closer = nopCloser{}

	if dir, err := os.UserConfigDir(); err == nil {
		if w, werr := newFileWriter(filepath.Join(dir, "ClipSave"), maxLogSize); werr == nil {
			out = io.MultiWriter(w, os.Stderr)
			closer = w
		}
	}

	return log.New(out, "", log.LstdFlags|log.Lmicroseconds), closer
}

type nopCloser struct{}

func (nopCloser) Close() error { return nil }

type fileWriter struct {
	mu   sync.Mutex
	path string
	max  int64
	file *os.File
	size int64
}

func newFileWriter(dir string, max int64) (*fileWriter, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	w := &fileWriter{path: filepath.Join(dir, logFileName), max: max}
	if err := w.reopen(); err != nil {
		return nil, err
	}
	if w.size >= w.max {
		w.rotate()
		if err := w.reopen(); err != nil {
			return nil, err
		}
	}

	return w, nil
}

func (w *fileWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.file != nil && w.size+int64(len(p)) > w.max {
		w.rotate()
	}
	if w.file == nil {
		if err := w.reopen(); err != nil {
			return 0, err
		}
	}

	n, err := w.file.Write(p)
	w.size += int64(n)

	return n, err
}

func (w *fileWriter) reopen() error {
	f, err := os.OpenFile(w.path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}

	fi, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return err
	}

	w.file = f
	w.size = fi.Size()

	return nil
}

func (w *fileWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.file == nil {
		return nil
	}

	err := w.file.Close()
	w.file = nil

	return err
}

func (w *fileWriter) rotate() {
	if w.file != nil {
		_ = w.file.Close()
		w.file = nil
	}

	backup := w.path + backupSuffix
	_ = os.Remove(backup)

	if err := os.Rename(w.path, backup); err != nil && !errors.Is(err, fs.ErrNotExist) {
		// Файл лога занят (например, открыт другим процессом и переименовать
		// его нельзя). Поднимаем предел на текущий размер, чтобы не пытаться
		// ротировать на каждой записи. Предел тогда действует до перезапуска,
		// и лог может стать больше 128 КиБ, пока файл занят.
		w.max = w.size + w.max
	}

	w.size = 0
}
