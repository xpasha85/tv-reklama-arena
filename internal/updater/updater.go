package updater

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"arena-converter/internal/media"
)

const (
	DefaultRepo      = "xpasha85/tv-reklama-arena"
	WindowsExeAsset  = "ArenaConverter.exe"
	FFmpegWindowsURL = "https://github.com/BtbN/FFmpeg-Builds/releases/download/latest/ffmpeg-master-latest-win64-gpl.zip"
)

// ReleaseInfo describes the latest GitHub release compared to the running build.
type ReleaseInfo struct {
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	Available      bool   `json:"available"`
	CanSelfUpdate  bool   `json:"canSelfUpdate"`
	ReleaseURL     string `json:"releaseUrl,omitempty"`
	DownloadURL    string `json:"downloadUrl,omitempty"`
	AssetSize      int64  `json:"assetSize,omitempty"`
	Notes          string `json:"notes,omitempty"`
	CheckedAt      string `json:"checkedAt,omitempty"`
}

// RepoName returns the GitHub owner/repo slug (overridable via ARENA_UPDATE_REPO).
func RepoName() string {
	if v := strings.TrimSpace(os.Getenv("ARENA_UPDATE_REPO")); v != "" {
		return v
	}
	return DefaultRepo
}

// CleanupOldBinary removes the leftover .old executable after a Windows self-update.
func CleanupOldBinary() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	_ = os.Remove(exe + ".old")
}

// CheckUpdate queries GitHub Releases for the latest version.
func CheckUpdate(ctx context.Context, currentVersion, repo string) (ReleaseInfo, error) {
	if repo == "" {
		repo = RepoName()
	}
	info := ReleaseInfo{
		CurrentVersion: currentVersion,
		CheckedAt:      time.Now().Format(time.RFC3339),
	}

	url := fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return info, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "ArenaConverter/"+currentVersion)

	client := &http.Client{Timeout: 12 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return info, fmt.Errorf("не удалось связаться с GitHub: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		// No releases published yet.
		info.LatestVersion = currentVersion
		return info, nil
	}
	if resp.StatusCode != http.StatusOK {
		return info, fmt.Errorf("GitHub API вернул статус %d", resp.StatusCode)
	}

	var gh struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
		Body    string `json:"body"`
		Assets  []struct {
			Name               string `json:"name"`
			Size               int64  `json:"size"`
			BrowserDownloadURL string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&gh); err != nil {
		return info, fmt.Errorf("ошибка разбора ответа GitHub: %w", err)
	}

	info.LatestVersion = strings.TrimSpace(gh.TagName)
	info.ReleaseURL = gh.HTMLURL
	info.Notes = strings.TrimSpace(gh.Body)
	for _, a := range gh.Assets {
		if strings.EqualFold(a.Name, WindowsExeAsset) {
			info.DownloadURL = a.BrowserDownloadURL
			info.AssetSize = a.Size
			break
		}
	}

	info.Available = isNewerVersion(info.LatestVersion, currentVersion)
	info.CanSelfUpdate = runtime.GOOS == "windows" && currentVersion != "" && currentVersion != "dev" && info.DownloadURL != ""
	return info, nil
}

// ApplyWindowsUpdate downloads the new ArenaConverter.exe and atomically swaps it in place.
func ApplyWindowsUpdate(ctx context.Context, downloadURL string, onProgress func(downloaded, total int64)) (string, error) {
	if runtime.GOOS != "windows" {
		return "", errors.New("автообновление поддерживается только на Windows")
	}
	if downloadURL == "" {
		return "", errors.New("в релизе отсутствует файл ArenaConverter.exe")
	}

	exePath, err := os.Executable()
	if err != nil {
		return "", err
	}
	exePath, err = filepath.EvalSymlinks(exePath)
	if err != nil {
		return "", err
	}

	newPath := exePath + ".new"
	oldPath := exePath + ".old"
	_ = os.Remove(newPath)
	_ = os.Remove(oldPath)

	if err := downloadFile(ctx, downloadURL, newPath, onProgress); err != nil {
		_ = os.Remove(newPath)
		return "", err
	}

	if err := verifyPEExecutable(newPath); err != nil {
		_ = os.Remove(newPath)
		return "", err
	}

	if err := os.Rename(exePath, oldPath); err != nil {
		_ = os.Remove(newPath)
		return "", fmt.Errorf("не удалось переименовать текущий exe: %w", err)
	}
	if err := os.Rename(newPath, exePath); err != nil {
		_ = os.Rename(oldPath, exePath)
		_ = os.Remove(newPath)
		return "", fmt.Errorf("не удалось заменить exe: %w", err)
	}
	return exePath, nil
}

// SpawnRestart starts the updated executable with --no-browser --restarting.
func SpawnRestart(exePath string) error {
	cmd := exec.Command(exePath, "--no-browser", "--restarting")
	cmd.Dir = filepath.Dir(exePath)
	return cmd.Start()
}

// DownloadFFmpegWindows downloads the official static FFmpeg Windows archive and extracts ffmpeg.exe + ffprobe.exe.
func DownloadFFmpegWindows(ctx context.Context, binDir string, onProgress func(pct float64, msg string)) (media.Binaries, error) {
	if runtime.GOOS != "windows" {
		return media.Binaries{}, errors.New("автозагрузка FFmpeg предназначена для Windows")
	}
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		return media.Binaries{}, err
	}

	tmpZip, err := os.CreateTemp(binDir, "ffmpeg-download-*.zip")
	if err != nil {
		return media.Binaries{}, err
	}
	zipPath := tmpZip.Name()
	_ = tmpZip.Close()
	defer os.Remove(zipPath)

	if onProgress != nil {
		onProgress(1, "Подключение к GitHub (FFmpeg-Builds)…")
	}
	if err := downloadFile(ctx, FFmpegWindowsURL, zipPath, func(done, total int64) {
		if onProgress == nil {
			return
		}
		if total > 0 {
			pct := (float64(done) / float64(total)) * 85.0
			onProgress(pct, fmt.Sprintf("Скачивание FFmpeg: %.1f / %.1f МБ", float64(done)/(1024*1024), float64(total)/(1024*1024)))
		} else {
			onProgress(20, fmt.Sprintf("Скачивание FFmpeg: %.1f МБ", float64(done)/(1024*1024)))
		}
	}); err != nil {
		return media.Binaries{}, err
	}

	if onProgress != nil {
		onProgress(88, "Распаковка ffmpeg.exe и ffprobe.exe…")
	}
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return media.Binaries{}, fmt.Errorf("ошибка чтения архива FFmpeg: %w", err)
	}
	defer zr.Close()

	var gotFFmpeg, gotFFprobe string
	for _, f := range zr.File {
		base := strings.ToLower(filepath.Base(f.Name))
		if base != "ffmpeg.exe" && base != "ffprobe.exe" {
			continue
		}
		dst := filepath.Join(binDir, base)
		if err := extractZipFile(f, dst); err != nil {
			return media.Binaries{}, err
		}
		if base == "ffmpeg.exe" {
			gotFFmpeg = dst
		} else {
			gotFFprobe = dst
		}
	}

	if gotFFmpeg == "" || gotFFprobe == "" {
		return media.Binaries{}, errors.New("в скачанном архиве не найдены ffmpeg.exe и ffprobe.exe")
	}
	if onProgress != nil {
		onProgress(100, "FFmpeg установлен")
	}
	return media.Binaries{FFmpeg: gotFFmpeg, FFprobe: gotFFprobe}, nil
}

func extractZipFile(zf *zip.File, dst string) error {
	rc, err := zf.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	tmp := dst + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, rc); err != nil {
		_ = out.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}

func downloadFile(ctx context.Context, url, dst string, onProgress func(downloaded, total int64)) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "ArenaConverter-Updater")

	client := &http.Client{Timeout: 15 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("ошибка скачивания: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("сервер вернул HTTP %d при скачивании", resp.StatusCode)
	}

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	total := resp.ContentLength
	var done int64
	buf := make([]byte, 64*1024)
	lastReport := time.Time{}

	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := out.Write(buf[:n]); werr != nil {
				return werr
			}
			done += int64(n)
			if onProgress != nil && (time.Since(lastReport) >= 120*time.Millisecond || rerr == io.EOF) {
				onProgress(done, total)
				lastReport = time.Now()
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return rerr
		}
	}
	return out.Close()
}

func verifyPEExecutable(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	st, err := f.Stat()
	if err != nil {
		return err
	}
	if st.Size() < 1024*1024 {
		return fmt.Errorf("скачанный файл слишком маленький (%d байт)", st.Size())
	}
	var hdr [2]byte
	if _, err := io.ReadFull(f, hdr[:]); err != nil {
		return err
	}
	if hdr[0] != 'M' || hdr[1] != 'Z' {
		return errors.New("скачанный файл не является корректным Windows .exe")
	}
	return nil
}

// isNewerVersion compares semver tags like "v1.2.3" against currentVersion.
func isNewerVersion(latest, current string) bool {
	if latest == "" || current == "" || current == "dev" {
		return false
	}
	lv := parseSemver(latest)
	cv := parseSemver(current)
	for i := 0; i < 3; i++ {
		if lv[i] != cv[i] {
			return lv[i] > cv[i]
		}
	}
	return false
}

func parseSemver(s string) [3]int {
	s = strings.TrimSpace(strings.TrimPrefix(s, "v"))
	if idx := strings.IndexAny(s, "-+"); idx >= 0 {
		s = s[:idx]
	}
	parts := strings.Split(s, ".")
	var out [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		n, _ := strconv.Atoi(parts[i])
		out[i] = n
	}
	return out
}
