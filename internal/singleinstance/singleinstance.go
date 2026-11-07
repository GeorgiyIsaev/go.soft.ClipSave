package singleinstance

import "errors"

// ErrAlreadyRunning означает, что другой экземпляр ClipSave уже работает.
var ErrAlreadyRunning = errors.New("ClipSave уже запущен")
