package storage

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const clipDirName = "ClipSave"

func Prepare() (string, error) {
	var problems []string

	for _, docs := range documentsCandidates() {
		dir := filepath.Join(docs, clipDirName)
		if err := Ensure(dir); err != nil {
			problems = append(problems, err.Error())
			continue
		}
		return dir, nil
	}

	if len(problems) == 0 {
		return "", fmt.Errorf("не удалось определить папку «Документы»")
	}
	return "", fmt.Errorf("не удалось подготовить папку сохранения: %s", strings.Join(problems, "; "))
}

func Ensure(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("не удалось создать папку %s: %w", dir, err)
	}
	return nil
}

func Open(dir string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", dir)
	case "linux":
		cmd = exec.Command("xdg-open", dir)
	default:
		return fmt.Errorf("открытие папки не поддерживается в %s", runtime.GOOS)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("не удалось запустить файловый менеджер: %w", err)
	}
	go func() { _ = cmd.Wait() }()

	return nil
}

func appendUnique(dirs []string, dir string) []string {
	if dir == "" {
		return dirs
	}

	dir = filepath.Clean(dir)
	for _, d := range dirs {
		if strings.EqualFold(d, dir) {
			return dirs
		}
	}

	return append(dirs, dir)
}
