//go:build windows

package singleinstance

import (
	"errors"
	"fmt"

	"golang.org/x/sys/windows"
)

// mutexName — имя именованного мьютекса. Префикс `Local\` делает его видимым
// только в текущем сеансе пользователя: у каждого пользователя свой ClipSave и
// своя папка «Документы», поэтому экземпляры разных сеансов друг другу не мешают.
//
// Переменная, а не константа: тесты подменяют имя, чтобы не конфликтовать с
// запущенным приложением.
var mutexName = `Local\go.soft.ClipSave`

// Lock — открытый мьютекс; закрывается в Release или при завершении процесса.
type Lock struct {
	handle windows.Handle
}

// Acquire создаёт именованный мьютекс и проверяет, не занят ли он другим
// экземпляром. Второй экземпляр получает ErrAlreadyRunning.
func Acquire() (*Lock, error) {
	name, err := windows.UTF16PtrFromString(mutexName)
	if err != nil {
		return nil, fmt.Errorf("некорректное имя мьютекса %q: %w", mutexName, err)
	}

	h, err := windows.CreateMutex(nil, false, name)

	switch {
	case err == nil:
		return &Lock{handle: h}, nil
	case errors.Is(err, windows.ERROR_ALREADY_EXISTS):
		// Мьютекс уже создан другим экземпляром; свой дескриптор не нужен.
		_ = windows.CloseHandle(h)
		return nil, ErrAlreadyRunning
	default:
		return nil, fmt.Errorf("не удалось создать мьютекс %q: %w", mutexName, err)
	}
}

// Release закрывает дескриптор мьютекса; последний закрытый дескриптор удаляет
// мьютекс, после чего можно запустить приложение заново.
func (l *Lock) Release() {
	if l == nil || l.handle == 0 {
		return
	}
	_ = windows.CloseHandle(l.handle)
	l.handle = 0
}
