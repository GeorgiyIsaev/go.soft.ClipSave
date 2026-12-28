//go:build linux

package notify

import "os/exec"

func Show(title, text string) {
	candidates := [][]string{
		{"zenity", "--info", "--title", title, "--text", text},
		{"kdialog", "--title", title, "--msgbox", text},
	}

	for _, args := range candidates {
		path, err := exec.LookPath(args[0])
		if err != nil {
			continue
		}
		if err = exec.Command(path, args[1:]...).Run(); err == nil {
			return
		}
	}
}
