package clipboard

import (
	"context"
	"errors"
	"fmt"
	"time"

	"golang.design/x/clipboard"
)

const (
	readAttempts   = 3
	readRetryDelay = 25 * time.Millisecond
)

var readOnce = func() ([]byte, error) {
	if err := clipboard.Init(); err != nil {
		return nil, fmt.Errorf("буфер обмена недоступен: %w", err)
	}
	return clipboard.Read(context.Background(), clipboard.FmtText)
}

func ReadText() (text string, ok bool, err error) {
	var lastErr error

	for attempt := 0; attempt < readAttempts; attempt++ {
		if attempt > 0 {
			time.Sleep(readRetryDelay)
		}

		buf, rerr := readOnce()
		if rerr == nil {
			if len(buf) == 0 {
				return "", false, nil
			}
			return string(buf), true, nil
		}

		if errors.Is(rerr, clipboard.ErrNoData) {
			return "", false, nil
		}
		lastErr = rerr
	}

	return "", false, fmt.Errorf("не удалось прочитать буфер обмена: %w", lastErr)
}
