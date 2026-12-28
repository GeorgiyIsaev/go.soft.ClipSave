package hotkey

import (
	"errors"
	"log"
	"sync"
	"time"

	hook "github.com/robotn/gohook"
)

const (
	maskCtrl  uint16 = 1<<1 | 1<<5
	repeatGap        = 10 * time.Millisecond

	// holdExpiry — максимальный разрыв между повторами KeyDown зажатой
	// клавиши. Если KeyUp потерялся, следующее KeyDown после такого разрыва
	// считается новым нажатием, иначе сохранение навсегда заблокируется.
	holdExpiry = time.Second

	// startTimeout — сколько ждать ответа хука при запуске.
	startTimeout = 2 * time.Second
)

// ErrHookUnavailable означает, что глобальный хук клавиатуры не установлен.
var ErrHookUnavailable = errors.New("не удалось установить глобальный хук Ctrl+C")

var copyKeycode = hook.Keycode["c"]

func ctrlPressed(mask uint16) bool { return mask&maskCtrl != 0 }

type pressTracker struct {
	held     bool
	lastUp   time.Time
	lastDown time.Time
}

func (p *pressTracker) keyDown(now time.Time) bool {
	recentUp := !p.lastUp.IsZero() && now.Sub(p.lastUp) < repeatGap
	p.lastUp = time.Time{}

	if recentUp {
		// X11 присылает автоповтор как KeyUp и сразу за ним KeyDown.
		p.held = true
		p.lastDown = now
		return false
	}

	// Автоповтор зажатой клавиши (Windows): KeyDown без KeyUp. Если KeyUp
	// потерялся, разрыв больше holdExpiry считается новым нажатием.
	if p.held && now.Sub(p.lastDown) < holdExpiry {
		p.lastDown = now
		return false
	}

	p.held = true
	p.lastDown = now
	return true
}

func (p *pressTracker) keyUp(now time.Time) {
	p.held = false
	p.lastDown = time.Time{}
	p.lastUp = now
}

type Watcher struct {
	log    *log.Logger
	onCopy func()
	events chan hook.Event
	done   chan struct{}
	stop   sync.Once
}

// Start включает глобальный хук Ctrl+C и ждёт подтверждения от системы.
// Если хук не установлен, возвращает ErrHookUnavailable и останавливает хук.
func Start(logger *log.Logger, onCopy func()) (*Watcher, error) {
	w := &Watcher{
		log:    logger,
		onCopy: onCopy,
		events: hook.Start(),
		done:   make(chan struct{}),
	}

	ready := make(chan error, 1)
	go w.watch(ready)

	select {
	case err := <-ready:
		if err != nil {
			return nil, err
		}
		return w, nil
	case <-time.After(startTimeout):
		w.Stop()
		return nil, ErrHookUnavailable
	}
}

func (w *Watcher) watch(ready chan<- error) {
	defer close(w.done)

	var tracker pressTracker
	reported := false

	for ev := range w.events {
		switch ev.Kind {
		case hook.HookEnabled:
			tracker = pressTracker{}
			w.log.Print("глобальный хук Ctrl+C установлен")
			if !reported {
				reported = true
				ready <- nil
			}
		case hook.HookDisabled:
			w.log.Print("не удалось установить глобальный хук Ctrl+C")
			if !reported {
				reported = true
				ready <- ErrHookUnavailable
			}
			return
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
