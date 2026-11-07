//go:build windows

package notify

import "golang.org/x/sys/windows"

const (
	// mbIconInformation — значок «i» в окне сообщения.
	mbIconInformation = 0x00000040
	// mbSetForeground и mbTopmost не дают сообщению потеряться за другими
	// окнами при запуске без консоли.
	mbSetForeground = 0x00010000
	mbTopmost       = 0x00040000
)

func Show(title, text string) {
	titlePtr, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return
	}
	textPtr, err := windows.UTF16PtrFromString(text)
	if err != nil {
		return
	}

	// 0 — окно без родителя.
	_, _ = windows.MessageBox(0, textPtr, titlePtr, mbIconInformation|mbSetForeground|mbTopmost)
}
