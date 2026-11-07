// Package tray показывает иконку ClipSave в системном трее и её меню.
package tray

import (
	"github.com/getlantern/systray"
)

// Options — параметры запуска иконки в трее.
type Options struct {
	// Icon — содержимое .ico (Windows) или .png (Linux).
	Icon []byte
	// Tooltip — всплывающая подсказка иконки.
	Tooltip string
	// OpenFolder вызывается при выборе пункта «Открыть папку».
	OpenFolder func()
	// OnExit вызывается после закрытия трея; здесь останавливаются хук и
	// сохранение файлов.
	OnExit func()
}

func Run(opts Options) {
	systray.Run(func() { opts.setup() }, opts.OnExit)
}

func (opts Options) openFolder() {
	if opts.OpenFolder == nil {
		return
	}
	opts.OpenFolder()
}

func (opts Options) setup() {
	systray.SetIcon(opts.Icon)
	systray.SetTooltip(opts.Tooltip)

	openItem := systray.AddMenuItem("Открыть папку", "Открыть папку с сохранёнными файлами")
	systray.AddSeparator()
	quitItem := systray.AddMenuItem("Выход", "Завершить ClipSave и убрать иконку из трея")

	go func() {
		for {
			select {
			case <-openItem.ClickedCh:
				opts.openFolder()
			case <-quitItem.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()
}
