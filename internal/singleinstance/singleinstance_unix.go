//go:build linux

package singleinstance

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// lockFileName — файл блокировки в папке конфигурации пользователя.
const lockFileName = "instance.lock"

// Lock — открытый файл блокировки; блокировка снимается в Release или при
// завершении процесса (ядро освобождает flock).
type Lock struct {
	file *os.File
}

// Acquire берёт эксклюзивную блокировку (flock) на файле в папке конфигурации
// пользователя. Если файл уже заблокирован другим экземпляром, возвращает
// ErrAlreadyRunning.
func Acquire() (*Lock, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("не удалось определить папку конфигурации: %w", err)
	}

	dir = filepath.Join(dir, "ClipSave")
	if err = os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("не удалось создать папку %s: %w", dir, err)
	}

	path := filepath.Join(dir, lockFileName)
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, fmt.Errorf("не удалось открыть файл блокировки %s: %w", path, err)
	}

	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
			return nil, ErrAlreadyRunning
		}
		return nil, fmt.Errorf("не удалось заблокировать %s: %w", path, err)
	}

	return &Lock{file: f}, nil
}

// Release снимает блокировку и закрывает файл. Сам файл остаётся на диске:
// удалять его нельзя, иначе два процесса смогут заблокировать разные файлы.
func (l *Lock) Release() {
	if l == nil || l.file == nil {
		return
	}
	_ = syscall.Flock(int(l.file.Fd()), syscall.LOCK_UN)
	_ = l.file.Close()
	l.file = nil
}
