package clipboard

import (
	"errors"
	"testing"

	"golang.design/x/clipboard"
)

func stubRead(t *testing.T, fn func() ([]byte, error)) *int {
	t.Helper()

	calls := 0
	original := readOnce
	readOnce = func() ([]byte, error) {
		calls++
		return fn()
	}
	t.Cleanup(func() { readOnce = original })

	return &calls
}

func TestReadTextRetriesBusyClipboard(t *testing.T) {
	attempt := 0
	calls := stubRead(t, func() ([]byte, error) {
		attempt++
		if attempt < readAttempts {
			return nil, clipboard.ErrUnavailable
		}
		return []byte("привет"), nil
	})

	text, ok, err := ReadText()
	if err != nil {
		t.Fatalf("ReadText: %v", err)
	}
	if !ok || text != "привет" {
		t.Fatalf("ReadText = (%q, %v), ожидалось (\"привет\", true)", text, ok)
	}
	if *calls != readAttempts {
		t.Fatalf("попыток чтения %d, ожидалось %d", *calls, readAttempts)
	}
}

func TestReadTextGivesUpAfterAttempts(t *testing.T) {
	calls := stubRead(t, func() ([]byte, error) { return nil, clipboard.ErrUnavailable })

	if _, ok, err := ReadText(); err == nil || ok {
		t.Fatalf("ожидалась ошибка после %d попыток, получено ok=%v err=%v", readAttempts, ok, err)
	}
	if *calls != readAttempts {
		t.Fatalf("попыток чтения %d, ожидалось %d", *calls, readAttempts)
	}
}

func TestReadTextDoesNotRetryWithoutTextFormat(t *testing.T) {
	calls := stubRead(t, func() ([]byte, error) { return nil, clipboard.ErrNoData })

	text, ok, err := ReadText()
	if err != nil || ok || text != "" {
		t.Fatalf("ReadText = (%q, %v, %v), ожидалось пустой буфер без ошибки", text, ok, err)
	}
	if *calls != 1 {
		t.Fatalf("попыток чтения %d, ожидалась 1", *calls)
	}
}

func TestReadTextEmptyBuffer(t *testing.T) {
	stubRead(t, func() ([]byte, error) { return nil, nil })

	if _, ok, err := ReadText(); err != nil || ok {
		t.Fatalf("пустой буфер: ok=%v err=%v", ok, err)
	}
}

func TestReadTextSurfacesLastError(t *testing.T) {
	boom := errors.New("boom")
	stubRead(t, func() ([]byte, error) { return nil, boom })

	if _, _, err := ReadText(); !errors.Is(err, boom) {
		t.Fatalf("ожидалась ошибка %v, получено %v", boom, err)
	}
}
