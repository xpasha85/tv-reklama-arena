//go:build darwin

package dialog

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

func pickFolder(title string) (string, error) {
	if title == "" {
		title = "Выберите папку с видео"
	}
	script := fmt.Sprintf(`POSIX path of (choose folder with prompt %q)`, title)
	return runOsaScript(script)
}

func pickFile(title string) (string, error) {
	if title == "" {
		title = "Выберите видеофайл"
	}
	script := fmt.Sprintf(`POSIX path of (choose file of type {"mp4", "mov", "mkv", "avi", "webm"} with prompt %q)`, title)
	return runOsaScript(script)
}

func pickImage(title string) (string, error) {
	if title == "" {
		title = "Выберите изображение (PNG, JPG, WebP)"
	}
	script := fmt.Sprintf(`POSIX path of (choose file of type {"png", "jpg", "jpeg", "webp", "bmp"} with prompt %q)`, title)
	return runOsaScript(script)
}

func runOsaScript(script string) (string, error) {
	cmd := exec.Command("osascript", "-e", script)
	var out, errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err != nil {
		errText := errBuf.String()
		if strings.Contains(errText, "-128") || strings.Contains(strings.ToLower(errText), "cancel") {
			return "", nil
		}
		return "", fmt.Errorf("osascript: %w: %s", err, strings.TrimSpace(errText))
	}
	res := strings.TrimSpace(out.String())
	if len(res) > 1 {
		res = strings.TrimRight(res, "/")
	}
	return res, nil
}
