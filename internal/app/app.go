package app

import (
	"errors"
	"runtime"

	clipsave "go.soft.ClipSave"
	"go.soft.ClipSave/internal/hotkey"
	"go.soft.ClipSave/internal/logging"
	"go.soft.ClipSave/internal/notify"
	"go.soft.ClipSave/internal/saver"
	"go.soft.ClipSave/internal/singleinstance"
	"go.soft.ClipSave/internal/storage"
	"go.soft.ClipSave/internal/tray"
)

const (
	tooltip     = "ClipSave — сохранение скопированного текста"
	notifyTitle = "ClipSave"
)

func Run() error {
	logger, closeLog := logging.New()
	defer closeLog.Close()

	lock, err := singleinstance.Acquire()
	if err != nil {
		if errors.Is(err, singleinstance.ErrAlreadyRunning) {
			logger.Print("ClipSave уже запущен — второй экземпляр завершается")
			notify.Show(notifyTitle, "ClipSave уже запущен: иконка программы находится в трее.")
			return nil
		}

		logger.Printf("не удалось проверить уже запущенный ClipSave: %v", err)
		notify.Show(notifyTitle, "Не удалось проверить, запущен ли ClipSave:\n\n"+err.Error())
		return err
	}
	defer lock.Release()

	dir, err := storage.Prepare()
	if err != nil {
		logger.Printf("старт прерван — нет папки для сохранения: %v", err)
		notify.Show(notifyTitle, "ClipSave не запущен: нет папки для сохранения файлов.\n\n"+err.Error())
		return err
	}
	logger.Printf("папка сохранения: %s", dir)

	s := saver.New(dir, logger)
	s.Start()

	w, err := hotkey.Start(logger, s.Trigger)
	if err != nil {
		logger.Printf("старт прерван — глобальный хук Ctrl+C не установлен: %v", err)
		notify.Show(notifyTitle, "ClipSave не запущен: не удалось установить глобальный перехват Ctrl+C.\n\n"+err.Error())
		s.Stop()
		return err
	}

	tray.Run(tray.Options{
		Icon:    icon(),
		Tooltip: tooltip,
		OpenFolder: func() {
			if err := storage.Open(dir); err != nil {
				logger.Printf("не удалось открыть папку %s: %v", dir, err)
				notify.Show(notifyTitle, "Не удалось открыть папку "+dir+":\n\n"+err.Error())
			}
		},
		OnExit: func() {
			w.Stop()
			s.Stop()
		},
	})

	logger.Print("ClipSave остановлен")

	return nil
}

func icon() []byte {
	if runtime.GOOS == "windows" {
		return clipsave.IconICO
	}
	return clipsave.IconPNG
}
