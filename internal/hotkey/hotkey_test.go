package hotkey

import (
	"errors"
	"io"
	"log"
	"testing"
	"time"

	hook "github.com/robotn/gohook"
)

func TestCtrlPressedAcceptsBothCtrlKeys(t *testing.T) {
	tests := []struct {
		name string
		mask uint16
		want bool
	}{
		{"левый Ctrl", 1 << 1, true},
		{"правый Ctrl", 1 << 5, true},
		{"оба Ctrl", 1<<1 | 1<<5, true},
		{"без модификаторов", 0, false},
		{"только Shift", 1 << 0, false},
		{"только Alt", 1 << 3, false},
	}

	for _, tc := range tests {
		if got := ctrlPressed(tc.mask); got != tc.want {
			t.Errorf("ctrlPressed(%s) = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestPressTrackerTriggersOncePerPress(t *testing.T) {
	var p pressTracker
	now := time.Now()

	if !p.keyDown(now) {
		t.Fatal("первое нажатие должно сохранять текст")
	}
	if p.keyDown(now.Add(time.Millisecond)) {
		t.Fatal("автоповтор зажатой клавиши не должен сохранять текст")
	}
	if p.keyDown(now.Add(2 * time.Millisecond)) {
		t.Fatal("автоповтор зажатой клавиши не должен сохранять текст")
	}

	p.keyUp(now.Add(300 * time.Millisecond))
	if !p.keyDown(now.Add(time.Second)) {
		t.Fatal("новое нажатие после отпускания должно сохранять текст")
	}
}

func TestPressTrackerIgnoresX11RepeatPair(t *testing.T) {
	var p pressTracker
	now := time.Now()

	if !p.keyDown(now) {
		t.Fatal("первое нажатие должно сохранять текст")
	}

	// X11 присылает автоповтор как KeyUp и сразу за ним KeyDown.
	repeat := now.Add(200 * time.Millisecond)
	p.keyUp(repeat)
	if p.keyDown(repeat.Add(time.Millisecond)) {
		t.Fatal("пара release+press от автоповтора не должна сохранять текст")
	}
	p.keyUp(repeat.Add(2 * time.Millisecond))
	if p.keyDown(repeat.Add(3 * time.Millisecond)) {
		t.Fatal("следующий автоповтор не должен сохранять текст")
	}

	// Настоящее отпускание и новое нажатие.
	p.keyUp(repeat.Add(500 * time.Millisecond))
	if !p.keyDown(repeat.Add(time.Second)) {
		t.Fatal("новое нажатие после отпускания должно сохранять текст")
	}
}

func TestPressTrackerRecoversAfterMissedKeyUp(t *testing.T) {
	var p pressTracker
	now := time.Now()

	if !p.keyDown(now) {
		t.Fatal("первое нажатие должно сохранять текст")
	}
	// KeyUp потерялся, но автоповтор ещё идёт — нажатие не новое.
	if p.keyDown(now.Add(100 * time.Millisecond)) {
		t.Fatal("автоповтор без KeyUp не должен сохранять текст")
	}
	// Пауза больше holdExpiry значит, что клавишу отпустили и нажали снова.
	if !p.keyDown(now.Add(100*time.Millisecond + holdExpiry + time.Millisecond)) {
		t.Fatal("нажатие после потерянного KeyUp должно сохранять текст")
	}
}

func TestWatcherReportsHookEnabled(t *testing.T) {
	w := testWatcher()
	ready := make(chan error, 1)
	go w.watch(ready)

	w.events <- hook.Event{Kind: hook.HookEnabled}
	if err := <-ready; err != nil {
		t.Fatalf("HookEnabled: %v, ожидалось nil", err)
	}

	close(w.events)
	<-w.done
}

func TestWatcherReportsHookDisabled(t *testing.T) {
	w := testWatcher()
	ready := make(chan error, 1)
	go w.watch(ready)

	w.events <- hook.Event{Kind: hook.HookDisabled}
	if err := <-ready; !errors.Is(err, ErrHookUnavailable) {
		t.Fatalf("HookDisabled: %v, ожидалось ErrHookUnavailable", err)
	}

	<-w.done
}

func testWatcher() *Watcher {
	return &Watcher{
		log:    log.New(io.Discard, "", 0),
		onCopy: func() {},
		events: make(chan hook.Event, 1),
		done:   make(chan struct{}),
	}
}

func TestPressTrackerSurvivesKeyUpWithoutKeyDown(t *testing.T) {
	var p pressTracker
	now := time.Now()

	p.keyUp(now) // хук включился, когда клавиша уже была отпущена
	if !p.keyDown(now.Add(time.Second)) {
		t.Fatal("нажатие после одиночного KeyUp должно сохранять текст")
	}
}
