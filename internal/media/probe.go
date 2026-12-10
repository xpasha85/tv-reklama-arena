package media

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

const (
	MetaComment        = "arena_anamorphic_3.06"
	OutWidth           = 1920
	OutHeight          = 1080
	OutFPS             = 30
	Stretch            = 1.7206
	UltrawideThreshold = 2.4
)

var supportedExts = map[string]bool{
	".mp4":  true,
	".mov":  true,
	".mkv":  true,
	".avi":  true,
	".webm": true,
}

// SupportedExt reports whether ext (with leading dot) is a supported video format.
func SupportedExt(ext string) bool {
	return supportedExts[strings.ToLower(ext)]
}

// FileInfo holds probed metadata and queue state for a video file.
type FileInfo struct {
	Path             string  `json:"path"`
	Name             string  `json:"name"`
	Width            int     `json:"width"`
	Height           int     `json:"height"`
	Aspect           float64 `json:"aspect"`
	FPS              float64 `json:"fps"`
	Duration         float64 `json:"duration"`
	SizeBytes        int64   `json:"sizeBytes"`
	ModTime          int64   `json:"modTime"`
	HasAudio         bool    `json:"hasAudio"`
	AlreadyConverted bool    `json:"alreadyConverted"`
	IsUltrawide      bool    `json:"isUltrawide"`
	EstimatedBytes   int64   `json:"estimatedBytes"`
	Selected         bool    `json:"selected"`
	Status           string  `json:"status"`
}

type ffprobeOutput struct {
	Streams []ffprobeStream `json:"streams"`
	Format  ffprobeFormat   `json:"format"`
}

type ffprobeStream struct {
	CodecType         string            `json:"codec_type"`
	Width             int               `json:"width"`
	Height            int               `json:"height"`
	SampleAspectRatio string            `json:"sample_aspect_ratio"`
	AvgFrameRate      string            `json:"avg_frame_rate"`
	RFrameRate        string            `json:"r_frame_rate"`
	Duration          string            `json:"duration"`
	Tags              map[string]string `json:"tags"`
	SideDataList      []struct {
		Rotation int `json:"rotation"`
	} `json:"side_data_list"`
}

type ffprobeFormat struct {
	Duration string            `json:"duration"`
	Size     string            `json:"size"`
	BitRate  string            `json:"bit_rate"`
	Tags     map[string]string `json:"tags"`
}

// ProbeFile inspects a video file using ffprobe.
func ProbeFile(ctx context.Context, ffprobePath, filePath string) (FileInfo, error) {
	stat, err := os.Stat(filePath)
	if err != nil {
		return FileInfo{}, err
	}

	cmd := exec.CommandContext(ctx, ffprobePath,
		"-v", "quiet",
		"-probesize", "5M",
		"-analyzeduration", "2M",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		filePath,
	)
	hideWindow(cmd)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return FileInfo{}, fmt.Errorf("ffprobe %s: %w (%s)", filepath.Base(filePath), err, strings.TrimSpace(stderr.String()))
	}

	var parsed ffprobeOutput
	if err := json.Unmarshal(stdout.Bytes(), &parsed); err != nil {
		return FileInfo{}, fmt.Errorf("ffprobe parse %s: %w", filepath.Base(filePath), err)
	}

	var videoStream *ffprobeStream
	hasAudio := false
	for i := range parsed.Streams {
		st := &parsed.Streams[i]
		switch st.CodecType {
		case "video":
			if videoStream == nil {
				videoStream = st
			}
		case "audio":
			hasAudio = true
		}
	}
	if videoStream == nil || videoStream.Width <= 0 || videoStream.Height <= 0 {
		return FileInfo{}, fmt.Errorf("в файле %s не найден видеопоток", filepath.Base(filePath))
	}

	w, h := videoStream.Width, videoStream.Height
	if absInt(streamRotation(videoStream))%180 == 90 {
		w, h = h, w
	}

	sar := parseRatio(videoStream.SampleAspectRatio, 1.0)
	aspect := (float64(w) * sar) / float64(h)

	fps := parseRatio(videoStream.AvgFrameRate, 0)
	if fps <= 0 {
		fps = parseRatio(videoStream.RFrameRate, 30)
	}

	duration := parseFloat(parsed.Format.Duration)
	if duration <= 0 {
		duration = parseFloat(videoStream.Duration)
	}

	sizeBytes := stat.Size()
	if s := parseInt64(parsed.Format.Size); s > 0 {
		sizeBytes = s
	}

	bitrate := parseFloat(parsed.Format.BitRate)
	if bitrate <= 0 && duration > 0 && sizeBytes > 0 {
		bitrate = float64(sizeBytes*8) / duration
	}

	alreadyConverted := hasArenaComment(parsed.Format.Tags)
	status := "pending"
	selected := true
	if alreadyConverted {
		status = "ready"
		selected = false
	}

	return FileInfo{
		Path:             filePath,
		Name:             filepath.Base(filePath),
		Width:            w,
		Height:           h,
		Aspect:           math.Round(aspect*10000) / 10000,
		FPS:              math.Round(fps*100) / 100,
		Duration:         math.Round(duration*100) / 100,
		SizeBytes:        sizeBytes,
		ModTime:          stat.ModTime().Unix(),
		HasAudio:         hasAudio,
		AlreadyConverted: alreadyConverted,
		IsUltrawide:      aspect >= UltrawideThreshold,
		EstimatedBytes:   estimateOutputBytes(bitrate, duration),
		Selected:         selected,
		Status:           status,
	}, nil
}

// Scan probes a single file or non-recursive directory of supported videos.
func Scan(ctx context.Context, ffprobePath, inputPath string) ([]FileInfo, bool, error) {
	return ScanWithProgress(ctx, ffprobePath, inputPath, nil)
}

// ScanWithProgress probes videos and reports (done, total) progress after each file.
func ScanWithProgress(ctx context.Context, ffprobePath, inputPath string, onProgress func(done, total int)) ([]FileInfo, bool, error) {
	inputPath = strings.TrimSpace(inputPath)
	if inputPath == "" {
		return nil, false, fmt.Errorf("укажите путь к папке или файлу")
	}
	absPath, err := filepath.Abs(inputPath)
	if err != nil {
		return nil, false, err
	}
	info, err := os.Stat(absPath)
	if err != nil {
		return nil, false, err
	}

	if !info.IsDir() {
		if !SupportedExt(filepath.Ext(absPath)) {
			return nil, false, fmt.Errorf("формат файла %s не поддерживается", filepath.Ext(absPath))
		}
		f, err := ProbeFile(ctx, ffprobePath, absPath)
		if err != nil {
			return nil, false, err
		}
		return []FileInfo{f}, false, nil
	}

	entries, err := os.ReadDir(absPath)
	if err != nil {
		return nil, true, err
	}

	var paths []string
	for _, entry := range entries {
		if entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		if SupportedExt(filepath.Ext(entry.Name())) {
			paths = append(paths, filepath.Join(absPath, entry.Name()))
		}
	}

	if len(paths) == 0 {
		return []FileInfo{}, true, nil
	}

	type result struct {
		info FileInfo
		err  error
	}

	jobs := make(chan string, len(paths))
	results := make(chan result, len(paths))
	workers := runtime.NumCPU()
	if workers < 4 {
		workers = 4
	} else if workers > 8 {
		workers = 8
	}
	if len(paths) < workers {
		workers = len(paths)
	}

	total := len(paths)
	if onProgress != nil {
		onProgress(0, total)
	}
	var doneCount atomic.Int64

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for p := range jobs {
				fi, err := ProbeFile(ctx, ffprobePath, p)
				results <- result{info: fi, err: err}
				if onProgress != nil {
					onProgress(int(doneCount.Add(1)), total)
				}
			}
		}()
	}
	for _, p := range paths {
		jobs <- p
	}
	close(jobs)
	wg.Wait()
	close(results)

	var files []FileInfo
	var firstErr error
	for r := range results {
		if r.err != nil {
			if firstErr == nil {
				firstErr = r.err
			}
			continue
		}
		files = append(files, r.info)
	}
	if len(files) == 0 && firstErr != nil {
		return nil, true, firstErr
	}

	sort.Slice(files, func(i, j int) bool {
		li := strings.ToLower(files[i].Name)
		lj := strings.ToLower(files[j].Name)
		if li == lj {
			return files[i].Name < files[j].Name
		}
		return li < lj
	})
	return files, true, nil
}

func estimateOutputBytes(sourceBitrate, duration float64) int64 {
	if duration <= 0 {
		return 0
	}
	targetBitrate := 7_500_000.0
	if sourceBitrate > 0 {
		targetBitrate = sourceBitrate * 0.85
		if targetBitrate < 3_500_000 {
			targetBitrate = 3_500_000
		} else if targetBitrate > 10_000_000 {
			targetBitrate = 10_000_000
		}
	}
	return int64((targetBitrate / 8.0) * duration)
}

func hasArenaComment(tags map[string]string) bool {
	for k, v := range tags {
		if strings.EqualFold(k, "comment") && strings.Contains(v, MetaComment) {
			return true
		}
	}
	return false
}

func streamRotation(st *ffprobeStream) int {
	for k, v := range st.Tags {
		if strings.EqualFold(k, "rotate") {
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
				return n
			}
		}
	}
	for _, sd := range st.SideDataList {
		if sd.Rotation != 0 {
			return sd.Rotation
		}
	}
	return 0
}

func parseRatio(raw string, fallback float64) float64 {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.EqualFold(raw, "N/A") {
		return fallback
	}
	if num, den, ok := strings.Cut(raw, ":"); ok {
		n := parseFloat(num)
		d := parseFloat(den)
		if n > 0 && d > 0 {
			return n / d
		}
		return fallback
	}
	if num, den, ok := strings.Cut(raw, "/"); ok {
		n := parseFloat(num)
		d := parseFloat(den)
		if n > 0 && d > 0 {
			return n / d
		}
		return fallback
	}
	if v := parseFloat(raw); v > 0 {
		return v
	}
	return fallback
}

func parseFloat(s string) float64 {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}

func parseInt64(s string) int64 {
	v, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return 0
	}
	return v
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
