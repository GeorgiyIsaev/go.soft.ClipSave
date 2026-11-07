package hotkey

import (
	"log"
	"sync"
	"time"

	hook "github.com/robotn/gohook"
)

const (
	maskCtrl  uint16 = 1<<1 | 1<<5
	repeatGap        = 10 * time.Millisecond
)

var copyKeycode = hook.Keycode["c"]

func ctrlPressed(mask uint16) bool { return mask&maskCtrl != 0 }

type pressTracker struct {
	held   bool
	lastUp time.Time
}

func (p *pressTracker) keyDown(now time.Time) bool {
	if !p.lastUp.IsZero() && now.Sub(p.lastUp) < repeatGap {
		p.lastUp = time.Time{}
		p.held = true
		return false
	}

	p.lastUp = time.Time{}
	if p.held {
		// Повторный KeyDown зажатой клавиши (автоповтор Windows).
		return false
	}

	p.held = true
	return true
}

func (p *pressTracker) keyUp(now time.Time) {
	p.held = false
	p.lastUp = now
}

type Watcher struct {
	log    *log.Logger
	onCopy func()
	events chan hook.Event
	done   chan struct{}
	stop   sync.Once
}

func Start(logger *log.Logger, onCopy func()) *Watcher {
	w := &Watcher{
		log:    logger,
		onCopy: onCopy,
		events: hook.Start(),
		done:   make(chan struct{}),
	}

	go w.watch()

	return w
}

func (w *Watcher) watch() {
	defer close(w.done)

	var tracker pressTracker

	for ev := range w.events {
		switch ev.Kind {
		case hook.HookEnabled:
			tracker = pressTracker{}
			w.log.Print("глобальный хук Ctrl+C установлен")
		case hook.HookDisabled:
			w.log.Print("не удалось установить глобальный хук Ctrl+C")
		case hook.KeyDown:
			if ev.Keycode != copyKeycode {
				continue
			}
			if !tracker.keyDown(time.Now()) {
				continue
			}
			if ctrlPressed(ev.Mask) {
				w.onCopy()
			}
		case hook.KeyUp:
			if ev.Keycode == copyKeycode {
				tracker.keyUp(time.Now())
			}
		}
	}
}

func (w *Watcher) Stop() {
	w.stop.Do(func() {
		hook.End()
		<-w.done
	})
}
