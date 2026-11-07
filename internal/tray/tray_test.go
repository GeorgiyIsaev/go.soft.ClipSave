package tray

import "testing"

func TestOpenFolderIgnoresNilCallback(t *testing.T) {
	var opts Options

	opts.openFolder()
}

func TestOpenFolderCallsCallback(t *testing.T) {
	called := false
	opts := Options{OpenFolder: func() { called = true }}

	opts.openFolder()

	if !called {
		t.Fatal("колбэк открытия папки не вызван")
	}
}
