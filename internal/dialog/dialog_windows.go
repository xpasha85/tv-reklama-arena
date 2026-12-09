//go:build windows

package dialog

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
)

func pickFolder(title string) (string, error) {
	if title == "" {
		title = "Выберите папку с видео"
	}
	safeTitle := strings.ReplaceAll(title, "'", "''")
	// shortcut: FolderBrowserDialog uses classic tree view on PowerShell 5.1; upgrade to COM IFileOpenDialog if Vista picker is needed.
	script := fmt.Sprintf(`[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
Add-Type -AssemblyName System.Windows.Forms
$owner = New-Object System.Windows.Forms.Form
$owner.TopMost = $true
$dlg = New-Object System.Windows.Forms.FolderBrowserDialog
$dlg.Description = '%s'
$dlg.ShowNewFolderButton = $true
if ($dlg.ShowDialog($owner) -eq [System.Windows.Forms.DialogResult]::OK) {
  [Console]::Out.Write($dlg.SelectedPath)
}
$owner.Dispose()`, safeTitle)
	return runPowerShell(script)
}

func pickFile(title string) (string, error) {
	if title == "" {
		title = "Выберите видеофайл"
	}
	safeTitle := strings.ReplaceAll(title, "'", "''")
	script := fmt.Sprintf(`[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
Add-Type -AssemblyName System.Windows.Forms
$owner = New-Object System.Windows.Forms.Form
$owner.TopMost = $true
$dlg = New-Object System.Windows.Forms.OpenFileDialog
$dlg.Title = '%s'
$dlg.Filter = 'Видеофайлы|*.mp4;*.mov;*.mkv;*.avi;*.webm|Все файлы|*.*'
if ($dlg.ShowDialog($owner) -eq [System.Windows.Forms.DialogResult]::OK) {
  [Console]::Out.Write($dlg.FileName)
}
$owner.Dispose()`, safeTitle)
	return runPowerShell(script)
}

func pickImage(title string) (string, error) {
	if title == "" {
		title = "Выберите изображение"
	}
	safeTitle := strings.ReplaceAll(title, "'", "''")
	script := fmt.Sprintf(`[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
Add-Type -AssemblyName System.Windows.Forms
$owner = New-Object System.Windows.Forms.Form
$owner.TopMost = $true
$dlg = New-Object System.Windows.Forms.OpenFileDialog
$dlg.Title = '%s'
$dlg.Filter = 'Изображения|*.png;*.jpg;*.jpeg;*.webp;*.bmp|Все файлы|*.*'
if ($dlg.ShowDialog($owner) -eq [System.Windows.Forms.DialogResult]::OK) {
  [Console]::Out.Write($dlg.FileName)
}
$owner.Dispose()`, safeTitle)
	return runPowerShell(script)
}

func runPowerShell(script string) (string, error) {
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-STA", "-WindowStyle", "Hidden", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	var out, errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("powershell dialog: %w: %s", err, strings.TrimSpace(errBuf.String()))
	}
	return strings.TrimSpace(out.String()), nil
}
