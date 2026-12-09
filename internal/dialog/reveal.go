package dialog

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// RevealPath opens the OS file manager highlighting the given file (or opening the directory).
func RevealPath(target string) error {
	p := strings.TrimSpace(target)
	if p == "" {
		return fmt.Errorf("путь не указан")
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return err
	}
	st, err := os.Stat(abs)
	if err != nil {
		// Fall back to parent directory if file no longer exists
		parent := filepath.Dir(abs)
		pst, perr := os.Stat(parent)
		if perr != nil || !pst.IsDir() {
			return fmt.Errorf("путь не найден: %s", abs)
		}
		abs = parent
		st = pst
	}

	switch runtime.GOOS {
	case "darwin":
		if st.IsDir() {
			return exec.Command("open", abs).Start()
		}
		return exec.Command("open", "-R", abs).Start()
	case "windows":
		if st.IsDir() {
			return exec.Command("explorer.exe", abs).Start()
		}
		return exec.Command("explorer.exe", "/select,"+abs).Start()
	default:
		dir := abs
		if !st.IsDir() {
			dir = filepath.Dir(abs)
		}
		return exec.Command("xdg-open", dir).Start()
	}
}
