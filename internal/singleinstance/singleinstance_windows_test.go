package singleinstance

import (
	"errors"
	"testing"
)

// useTestMutex подменяет имя мьютекса на уникальное: иначе тесты конфликтовали бы
// с запущенным экземпляром ClipSave.
func useTestMutex(t *testing.T) {
	t.Helper()

	original := mutexName
	mutexName = `Local\go.soft.ClipSave-test-` + t.Name()
	t.Cleanup(func() { mutexName = original })
}

func TestSecondAcquireReportsAlreadyRunning(t *testing.T) {
	useTestMutex(t)

	first, err := Acquire()
	if err != nil {
		t.Fatalf("первый Acquire: %v", err)
	}
	defer first.Release()

	if _, err = Acquire(); !errors.Is(err, ErrAlreadyRunning) {
		t.Fatalf("второй Acquire вернул %v, ожидалось ErrAlreadyRunning", err)
	}
}

func TestAcquireAfterRelease(t *testing.T) {
	useTestMutex(t)

	first, err := Acquire()
	if err != nil {
		t.Fatalf("первый Acquire: %v", err)
	}
	first.Release()

	second, err := Acquire()
	if err != nil {
		t.Fatalf("Acquire после Release: %v", err)
	}
	second.Release()
}

func TestReleaseIsIdempotent(t *testing.T) {
	useTestMutex(t)

	lock, err := Acquire()
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}

	lock.Release()
	lock.Release()

	var nilLock *Lock
	nilLock.Release()
}
