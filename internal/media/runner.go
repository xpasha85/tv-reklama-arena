package media

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"arena-converter/internal/config"
)

// JobRequest describes a batch or concat conversion job.
type JobRequest struct {
	JobID      string                 `json:"jobId"`
	SourcePath string                 `json:"sourcePath"`
	IsDir      bool                   `json:"isDir"`
	Files      []FileInfo             `json:"files"`
	Settings   config.ConvertSettings `json:"settings"`
	Encoder    EncoderInfo            `json:"-"`
}

// JobEvent is emitted via SSE during conversion.
type JobEvent struct {
	Type        string  `json:"type"`
	JobID       string  `json:"jobId"`
	Path        string  `json:"path,omitempty"`
	Name        string  `json:"name,omitempty"`
	Index       int     `json:"index"`
	Total       int     `json:"total"`
	FilePct     float64 `json:"filePct"`
	OverallPct  float64 `json:"overallPct"`
	Status      string  `json:"status,omitempty"`
	ActualBytes int64   `json:"actualBytes,omitempty"`
	OutputPath  string  `json:"outputPath,omitempty"`
	Message     string  `json:"message,omitempty"`
}

// EmitFunc receives job progress events.
type EmitFunc func(JobEvent)

// RenderPreviewFrame renders a single 1920x1080 JPEG frame at timeSec.
func RenderPreviewFrame(ctx context.Context, bins Binaries, filePath string, timeSec float64, cfg config.ConvertSettings) ([]byte, Geometry, error) {
	cfg.Sanitize()
	info, err := ProbeFile(ctx, bins.FFprobe, filePath)
	if err != nil {
		return nil, Geometry{}, err
	}
	if timeSec < 0 {
		timeSec = 0
	}
	if info.Duration > 0.2 && timeSec > info.Duration-0.1 {
		timeSec = math.Max(0, info.Duration-0.1)
	}

	geom := ComputeGeometry(info.Aspect, cfg.Position)
	maskPath, cleanup, err := maybeCreateMask(geom, cfg)
	if err != nil {
		return nil, geom, err
	}
	defer cleanup()

	layers, cleanupLayers, err := PrepareLayers(cfg.Layers)
	if err != nil {
		return nil, geom, err
	}
	defer cleanupLayers()

	args := []string{
		"-hide_banner", "-loglevel", "error",
		"-ss", fmt.Sprintf("%.3f", timeSec),
		"-i", filePath,
	}
	nextInputIdx := 1
	if maskPath != "" {
		args = append(args, "-i", maskPath)
		nextInputIdx++
	}
	firstLayerIdx := nextInputIdx
	for _, l := range layers {
		args = append(args, "-i", l.InputPath)
		nextInputIdx++
	}
	graph := BuildVideoFilterGraphWithLayers(geom, cfg, maskPath != "", layers, firstLayerIdx, 0, 0, info.Duration)
	args = append(args,
		"-filter_complex", graph,
		"-map", "[vout]",
		"-frames:v", "1",
		"-f", "image2",
		"-vcodec", "mjpeg",
		"-q:v", "3",
		"pipe:1",
	)

	cmd := exec.CommandContext(ctx, bins.FFmpeg, args...)
	hideWindow(cmd)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, geom, fmt.Errorf("ffmpeg preview frame: %w (%s)", err, strings.TrimSpace(stderr.String()))
	}
	return stdout.Bytes(), geom, nil
}

// RenderPreviewClip renders a fast 3-second MP4 preview clip starting at timeSec.
func RenderPreviewClip(ctx context.Context, bins Binaries, filePath string, timeSec float64, cfg config.ConvertSettings, outPath string) (Geometry, error) {
	cfg.Sanitize()
	info, err := ProbeFile(ctx, bins.FFprobe, filePath)
	if err != nil {
		return Geometry{}, err
	}
	if timeSec < 0 {
		timeSec = 0
	}
	if info.Duration > 0.5 && timeSec > info.Duration-0.5 {
		timeSec = math.Max(0, info.Duration-0.5)
	}

	geom := ComputeGeometry(info.Aspect, cfg.Position)
	maskPath, cleanup, err := maybeCreateMask(geom, cfg)
	if err != nil {
		return geom, err
	}
	defer cleanup()

	layers, cleanupLayers, err := PrepareLayers(cfg.Layers)
	if err != nil {
		return geom, err
	}
	defer cleanupLayers()

	tmpOut := outPath + ".tmp.mp4"
	_ = os.Remove(tmpOut)

	args := []string{
		"-y", "-hide_banner", "-loglevel", "error",
		"-ss", fmt.Sprintf("%.3f", timeSec),
		"-t", "3",
		"-i", filePath,
	}
	nextInputIdx := 1
	if maskPath != "" {
		args = append(args, "-i", maskPath)
		nextInputIdx++
	}
	firstLayerIdx := nextInputIdx
	for _, l := range layers {
		args = append(args, "-i", l.InputPath)
		nextInputIdx++
	}
	graph := BuildVideoFilterGraphWithLayers(geom, cfg, maskPath != "", layers, firstLayerIdx, 0, 0, 3.0)
	args = append(args,
		"-filter_complex", graph,
		"-map", "[vout]",
		"-c:v", "libx264",
		"-pix_fmt", "yuv420p",
		"-crf", "24",
		"-preset", "ultrafast",
		"-an",
		"-movflags", "+faststart",
		tmpOut,
	)

	cmd := exec.CommandContext(ctx, bins.FFmpeg, args...)
	hideWindow(cmd)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		_ = os.Remove(tmpOut)
		return geom, fmt.Errorf("ffmpeg preview clip: %w (%s)", err, strings.TrimSpace(stderr.String()))
	}
	if err := os.Rename(tmpOut, outPath); err != nil {
		_ = os.Remove(tmpOut)
		return geom, err
	}
	return geom, nil
}

// RunBatch converts each selected file individually.
func RunBatch(ctx context.Context, bins Binaries, req JobRequest, emit EmitFunc) {
	req.Settings.Sanitize()
	total := len(req.Files)
	if total == 0 {
		emit(JobEvent{Type: "job_error", JobID: req.JobID, Message: "Нет выбранных файлов для обработки"})
		return
	}

	emit(JobEvent{Type: "job_started", JobID: req.JobID, Total: total})

	doneCount := 0
	lastOutPath := ""
	for i, f := range req.Files {
		if ctx.Err() != nil {
			emit(JobEvent{Type: "job_cancelled", JobID: req.JobID, Index: i, Total: total, Message: "Отменено пользователем"})
			return
		}

		outPath := ResolveBatchOutputPath(f.Path, req.SourcePath, req.IsDir, req.Settings.OutputDir)
		if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
			emit(JobEvent{
				Type: "file_done", JobID: req.JobID, Path: f.Path, Name: f.Name,
				Index: i, Total: total, Status: "error", Message: err.Error(),
			})
			continue
		}

		if !req.Settings.Overwrite {
			if st, err := os.Stat(outPath); err == nil && !st.IsDir() {
				doneCount++
				lastOutPath = outPath
				emit(JobEvent{
					Type: "file_done", JobID: req.JobID, Path: f.Path, Name: f.Name,
					Index: i, Total: total, FilePct: 100,
					OverallPct:  pct(doneCount, total),
					Status:      "skipped",
					ActualBytes: st.Size(),
					OutputPath:  outPath,
					Message:     "Пропущен (файл уже существует)",
				})
				continue
			}
		}

		emit(JobEvent{
			Type: "file_progress", JobID: req.JobID, Path: f.Path, Name: f.Name,
			Index: i, Total: total, FilePct: 0, OverallPct: pct(i, total), Status: "processing",
		})

		actualBytes, err := convertSingleFile(ctx, bins, f, outPath, req.Settings, req.Encoder, func(fp float64) {
			emit(JobEvent{
				Type: "file_progress", JobID: req.JobID, Path: f.Path, Name: f.Name,
				Index: i, Total: total, FilePct: fp,
				OverallPct: ((float64(i) + fp/100.0) / float64(total)) * 100.0,
				Status:     "processing",
			})
		})
		if err != nil {
			if errors.Is(err, context.Canceled) || ctx.Err() != nil {
				emit(JobEvent{Type: "job_cancelled", JobID: req.JobID, Index: i, Total: total, Message: "Отменено пользователем"})
				return
			}
			emit(JobEvent{
				Type: "file_done", JobID: req.JobID, Path: f.Path, Name: f.Name,
				Index: i, Total: total, OverallPct: pct(i+1, total), Status: "error", Message: err.Error(),
			})
			continue
		}

		doneCount++
		lastOutPath = outPath
		emit(JobEvent{
			Type: "file_done", JobID: req.JobID, Path: f.Path, Name: f.Name,
			Index: i, Total: total, FilePct: 100, OverallPct: pct(i+1, total),
			Status: "done", ActualBytes: actualBytes, OutputPath: outPath,
		})
	}

	emit(JobEvent{
		Type: "job_done", JobID: req.JobID, Total: total, OverallPct: 100,
		OutputPath: lastOutPath,
		Message:    fmt.Sprintf("Готово: %d из %d", doneCount, total),
	})
}

func convertSingleFile(ctx context.Context, bins Binaries, f FileInfo, outPath string, cfg config.ConvertSettings, enc EncoderInfo, onProgress func(float64)) (int64, error) {
	geom := ComputeGeometry(f.Aspect, cfg.Position)
	maskPath, cleanup, err := maybeCreateMask(geom, cfg)
	if err != nil {
		return 0, err
	}
	defer cleanup()

	layers, cleanupLayers, err := PrepareLayers(cfg.Layers)
	if err != nil {
		return 0, err
	}
	defer cleanupLayers()

	tmpOut := outPath + ".tmp.mp4"
	_ = os.Remove(tmpOut)

	baseArgs := []string{"-y", "-hide_banner", "-loglevel", "error", "-i", f.Path}
	nextInputIdx := 1
	if maskPath != "" {
		baseArgs = append(baseArgs, "-i", maskPath)
		nextInputIdx++
	}
	firstLayerIdx := nextInputIdx
	for _, l := range layers {
		baseArgs = append(baseArgs, "-i", l.InputPath)
		nextInputIdx++
	}
	graph := BuildVideoFilterGraphWithLayers(geom, cfg, maskPath != "", layers, firstLayerIdx, cfg.FadeSec, cfg.FadeSec, f.Duration)
	baseArgs = append(baseArgs, "-filter_complex", graph, "-map", "[vout]")

	if !cfg.Mute && f.HasAudio {
		baseArgs = append(baseArgs, "-map", "0:a:0")
		if af := buildAudioFadeFilter(cfg.FadeSec, cfg.FadeSec, f.Duration); af != "" {
			baseArgs = append(baseArgs, "-af", af)
		}
		baseArgs = append(baseArgs, "-c:a", "aac", "-ar", "48000", "-ac", "2", "-b:a", "192k")
	} else {
		baseArgs = append(baseArgs, "-an")
	}

	tailArgs := []string{
		"-movflags", "+faststart",
		"-metadata", "comment=" + MetaComment,
		tmpOut,
	}

	if err := runEncodeWithFallback(ctx, bins.FFmpeg, baseArgs, tailArgs, enc, "final", f.Duration, onProgress); err != nil {
		_ = os.Remove(tmpOut)
		return 0, err
	}
	if err := os.Rename(tmpOut, outPath); err != nil {
		_ = os.Remove(tmpOut)
		return 0, err
	}
	st, err := os.Stat(outPath)
	if err != nil {
		return 0, err
	}
	return st.Size(), nil
}

// RunConcat normalizes all selected files and merges them with xfade into one MP4.
func RunConcat(ctx context.Context, bins Binaries, req JobRequest, emit EmitFunc) {
	req.Settings.Sanitize()
	total := len(req.Files)
	if total == 0 {
		emit(JobEvent{Type: "job_error", JobID: req.JobID, Message: "Нет выбранных файлов для склейки"})
		return
	}

	outPath := ResolveConcatOutputPath(req.Files[0].Path, req.SourcePath, req.IsDir, req.Settings.OutputDir, req.Settings.OutputName)
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		emit(JobEvent{Type: "job_error", JobID: req.JobID, Message: err.Error()})
		return
	}

	if !req.Settings.Overwrite {
		if st, err := os.Stat(outPath); err == nil && !st.IsDir() {
			emit(JobEvent{
				Type: "job_done", JobID: req.JobID, Total: total, OverallPct: 100,
				OutputPath: outPath, ActualBytes: st.Size(),
				Message: "Пропущено: итоговый файл уже существует",
			})
			return
		}
	}

	emit(JobEvent{Type: "job_started", JobID: req.JobID, Total: total})

	tmpDir, err := os.MkdirTemp("", "arena-concat-*")
	if err != nil {
		emit(JobEvent{Type: "job_error", JobID: req.JobID, Message: err.Error()})
		return
	}
	defer os.RemoveAll(tmpDir)

	type segment struct {
		path     string
		duration float64
	}
	segments := make([]segment, 0, total)

	// Stage A: normalize each clip (0% -> 70% overall).
	for i, f := range req.Files {
		if ctx.Err() != nil {
			emit(JobEvent{Type: "job_cancelled", JobID: req.JobID, Index: i, Total: total, Message: "Отменено пользователем"})
			return
		}
		emit(JobEvent{
			Type: "file_progress", JobID: req.JobID, Path: f.Path, Name: f.Name,
			Index: i, Total: total, FilePct: 0,
			OverallPct: (float64(i) / float64(total)) * 70.0,
			Status:     "processing",
		})

		segPath := filepath.Join(tmpDir, fmt.Sprintf("seg_%03d.mp4", i))
		if err := renderNormalizedSegment(ctx, bins, f, segPath, req.Settings, req.Encoder, func(fp float64) {
			emit(JobEvent{
				Type: "file_progress", JobID: req.JobID, Path: f.Path, Name: f.Name,
				Index: i, Total: total, FilePct: fp,
				OverallPct: ((float64(i) + fp/100.0) / float64(total)) * 70.0,
				Status:     "processing",
			})
		}); err != nil {
			if errors.Is(err, context.Canceled) || ctx.Err() != nil {
				emit(JobEvent{Type: "job_cancelled", JobID: req.JobID, Index: i, Total: total, Message: "Отменено пользователем"})
				return
			}
			emit(JobEvent{Type: "job_error", JobID: req.JobID, Path: f.Path, Name: f.Name, Message: err.Error()})
			return
		}

		segInfo, err := ProbeFile(ctx, bins.FFprobe, segPath)
		if err != nil {
			emit(JobEvent{Type: "job_error", JobID: req.JobID, Path: f.Path, Name: f.Name, Message: err.Error()})
			return
		}
		segments = append(segments, segment{path: segPath, duration: segInfo.Duration})

		emit(JobEvent{
			Type: "file_done", JobID: req.JobID, Path: f.Path, Name: f.Name,
			Index: i, Total: total, FilePct: 100,
			OverallPct: (float64(i+1) / float64(total)) * 70.0,
			Status:     "done",
		})
	}

	// Stage B: merge segments with xfade (70% -> 100% overall).
	tmpOut := outPath + ".tmp.mp4"
	_ = os.Remove(tmpOut)

	var args []string
	var totalOutDur float64
	args = append(args, "-y", "-hide_banner", "-loglevel", "error")
	for _, seg := range segments {
		args = append(args, "-i", seg.path)
	}

	if len(segments) == 1 {
		totalOutDur = segments[0].duration
		fIn, fOut := clampFades(req.Settings.FadeSec, req.Settings.FadeSec, totalOutDur)
		vFilters := []string{fmt.Sprintf("[0:v:0]fps=%d,settb=AVTB", OutFPS)}
		if fIn > 0.05 {
			vFilters = append(vFilters, fmt.Sprintf("fade=t=in:st=0:d=%.2f", fIn))
		}
		if fOut > 0.05 && totalOutDur > fOut {
			vFilters = append(vFilters, fmt.Sprintf("fade=t=out:st=%.3f:d=%.2f", totalOutDur-fOut, fOut))
		}
		graph := strings.Join(vFilters, ",") + "[vout]"
		if !req.Settings.Mute {
			if af := buildAudioFadeFilter(fIn, fOut, totalOutDur); af != "" {
				graph += ";[0:a:0]" + af + "[aout]"
			} else {
				graph += ";[0:a:0]acopy[aout]"
			}
		}
		args = append(args, "-filter_complex", graph, "-map", "[vout]")
		if !req.Settings.Mute {
			args = append(args, "-map", "[aout]", "-c:a", "aac", "-ar", "48000", "-ac", "2", "-b:a", "192k")
		} else {
			args = append(args, "-an")
		}
	} else {
		var filterParts []string
		for i := range segments {
			filterParts = append(filterParts, fmt.Sprintf("[%d:v:0]fps=%d,settb=AVTB[vn_%d]", i, OutFPS, i))
		}

		curDur := segments[0].duration
		curV := "vn_0"
		curA := "0:a:0"
		for i := 1; i < len(segments); i++ {
			minClip := math.Min(curDur, segments[i].duration)
			xf := req.Settings.XfadeSec
			maxXF := minClip/2.0 - 0.1
			if maxXF < 0.05 {
				maxXF = 0.05
			}
			if xf > maxXF {
				xf = maxXF
			}
			offset := curDur - xf
			if offset < 0 {
				offset = 0
			}
			nextV := fmt.Sprintf("vx_%d", i)
			filterParts = append(filterParts, fmt.Sprintf("[%s][vn_%d]xfade=transition=fade:duration=%.3f:offset=%.3f[%s]", curV, i, xf, offset, nextV))
			if !req.Settings.Mute {
				nextA := fmt.Sprintf("ax_%d", i)
				filterParts = append(filterParts, fmt.Sprintf("[%s][%d:a:0]acrossfade=d=%.3f:c1=tri:c2=tri[%s]", curA, i, xf, nextA))
				curA = nextA
			}
			curDur = offset + segments[i].duration
			curV = nextV
		}
		totalOutDur = curDur

		fIn, fOut := clampFades(req.Settings.FadeSec, req.Settings.FadeSec, totalOutDur)
		var vEdge []string
		if fIn > 0.05 {
			vEdge = append(vEdge, fmt.Sprintf("fade=t=in:st=0:d=%.2f", fIn))
		}
		if fOut > 0.05 && totalOutDur > fOut {
			vEdge = append(vEdge, fmt.Sprintf("fade=t=out:st=%.3f:d=%.2f", totalOutDur-fOut, fOut))
		}
		if len(vEdge) > 0 {
			filterParts = append(filterParts, fmt.Sprintf("[%s]%s[vout]", curV, strings.Join(vEdge, ",")))
		} else {
			filterParts = append(filterParts, fmt.Sprintf("[%s]null[vout]", curV))
		}

		if !req.Settings.Mute {
			if af := buildAudioFadeFilter(fIn, fOut, totalOutDur); af != "" {
				filterParts = append(filterParts, fmt.Sprintf("[%s]%s[aout]", curA, af))
			} else {
				filterParts = append(filterParts, fmt.Sprintf("[%s]acopy[aout]", curA))
			}
		}

		args = append(args, "-filter_complex", strings.Join(filterParts, ";"), "-map", "[vout]")
		if !req.Settings.Mute {
			args = append(args, "-map", "[aout]", "-c:a", "aac", "-ar", "48000", "-ac", "2", "-b:a", "192k")
		} else {
			args = append(args, "-an")
		}
	}

	tailArgs := []string{
		"-movflags", "+faststart",
		"-metadata", "comment=" + MetaComment,
		tmpOut,
	}

	if err := runEncodeWithFallback(ctx, bins.FFmpeg, args, tailArgs, req.Encoder, "final", totalOutDur, func(fp float64) {
		emit(JobEvent{
			Type: "file_progress", JobID: req.JobID, Name: filepath.Base(outPath),
			Index: total - 1, Total: total, FilePct: fp,
			OverallPct: 70.0 + (fp/100.0)*30.0,
			Status:     "merging",
		})
	}); err != nil {
		_ = os.Remove(tmpOut)
		if errors.Is(err, context.Canceled) || ctx.Err() != nil {
			emit(JobEvent{Type: "job_cancelled", JobID: req.JobID, Total: total, Message: "Отменено пользователем"})
			return
		}
		emit(JobEvent{Type: "job_error", JobID: req.JobID, Message: err.Error()})
		return
	}

	if err := os.Rename(tmpOut, outPath); err != nil {
		_ = os.Remove(tmpOut)
		emit(JobEvent{Type: "job_error", JobID: req.JobID, Message: err.Error()})
		return
	}
	st, err := os.Stat(outPath)
	if err != nil {
		emit(JobEvent{Type: "job_error", JobID: req.JobID, Message: err.Error()})
		return
	}

	emit(JobEvent{
		Type: "job_done", JobID: req.JobID, Total: total, OverallPct: 100,
		ActualBytes: st.Size(), OutputPath: outPath,
		Message: "Склейка завершена: " + filepath.Base(outPath),
	})
}

func renderNormalizedSegment(ctx context.Context, bins Binaries, f FileInfo, segPath string, cfg config.ConvertSettings, enc EncoderInfo, onProgress func(float64)) error {
	geom := ComputeGeometry(f.Aspect, cfg.Position)
	maskPath, cleanup, err := maybeCreateMask(geom, cfg)
	if err != nil {
		return err
	}
	defer cleanup()

	layers, cleanupLayers, err := PrepareLayers(cfg.Layers)
	if err != nil {
		return err
	}
	defer cleanupLayers()

	args := []string{"-y", "-hide_banner", "-loglevel", "error", "-i", f.Path}
	nextInputIdx := 1
	if maskPath != "" {
		args = append(args, "-i", maskPath)
		nextInputIdx++
	}

	anullIdx := -1
	if !cfg.Mute && !f.HasAudio {
		args = append(args, "-f", "lavfi", "-i", "anullsrc=r=48000:cl=stereo")
		anullIdx = nextInputIdx
		nextInputIdx++
	}

	firstLayerIdx := nextInputIdx
	for _, l := range layers {
		args = append(args, "-i", l.InputPath)
		nextInputIdx++
	}

	graph := BuildVideoFilterGraphWithLayers(geom, cfg, maskPath != "", layers, firstLayerIdx, 0, 0, f.Duration)
	args = append(args, "-filter_complex", graph, "-map", "[vout]")

	if !cfg.Mute {
		if f.HasAudio {
			args = append(args,
				"-map", "0:a:0",
				"-af", "aresample=48000,aformat=sample_fmts=fltp:channel_layouts=stereo,apad",
				"-shortest",
			)
		} else {
			args = append(args,
				"-map", fmt.Sprintf("%d:a:0", anullIdx),
				"-shortest",
			)
		}
		args = append(args, "-c:a", "aac", "-ar", "48000", "-ac", "2", "-b:a", "192k")
	} else {
		args = append(args, "-an")
	}

	return runEncodeWithFallback(ctx, bins.FFmpeg, args, []string{segPath}, enc, "segment", f.Duration, onProgress)
}

func runEncodeWithFallback(ctx context.Context, ffmpegPath string, baseArgs, tailArgs []string, enc EncoderInfo, profile string, totalDuration float64, onProgress func(float64)) error {
	buildArgs := func(e EncoderInfo) []string {
		out := make([]string, 0, len(baseArgs)+12+len(tailArgs))
		out = append(out, baseArgs...)
		out = append(out, VideoEncoderArgs(e, profile)...)
		out = append(out, tailArgs...)
		return out
	}

	err := runFFmpegWithProgress(ctx, ffmpegPath, buildArgs(enc), totalDuration, onProgress)
	if err != nil && enc.Hardware && ctx.Err() == nil && !errors.Is(err, context.Canceled) {
		return runFFmpegWithProgress(ctx, ffmpegPath, buildArgs(CPUEncoder()), totalDuration, onProgress)
	}
	return err
}

func runFFmpegWithProgress(ctx context.Context, ffmpegPath string, baseArgs []string, totalDuration float64, onProgress func(float64)) error {
	args := append([]string{"-progress", "pipe:1", "-nostats"}, baseArgs...)
	cmd := exec.CommandContext(ctx, ffmpegPath, args...)
	hideWindow(cmd)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	var stderr tailBuffer
	stderr.limit = 8192
	cmd.Stderr = &stderr

	if err := cmd.Start(); err != nil {
		return err
	}

	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "out_time_us=") {
			val := strings.TrimPrefix(line, "out_time_us=")
			if us, err := strconv.ParseInt(val, 10, 64); err == nil && totalDuration > 0 && onProgress != nil {
				p := (float64(us) / 1_000_000.0 / totalDuration) * 100.0
				if p < 0 {
					p = 0
				} else if p > 99.9 {
					p = 99.9
				}
				onProgress(p)
			}
		} else if line == "progress=end" && onProgress != nil {
			onProgress(100)
		}
	}

	if err := cmd.Wait(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			return err
		}
		return fmt.Errorf("%w: %s", err, msg)
	}
	return nil
}

// ResolveBatchOutputPath determines the safe output MP4 path for a single file.
func ResolveBatchOutputPath(inPath, sourcePath string, isDir bool, outputDir string) string {
	stem := strings.TrimSuffix(filepath.Base(inPath), filepath.Ext(inPath))
	inDir := filepath.Dir(inPath)

	var targetDir string
	if strings.TrimSpace(outputDir) != "" {
		targetDir = filepath.Clean(outputDir)
	} else if isDir {
		targetDir = filepath.Join(filepath.Clean(sourcePath), "output")
	} else {
		targetDir = inDir
	}

	candidate := filepath.Join(targetDir, stem+".mp4")
	if !isDir && strings.TrimSpace(outputDir) == "" {
		candidate = filepath.Join(targetDir, stem+"_arena.mp4")
	}
	if strings.EqualFold(filepath.Clean(candidate), filepath.Clean(inPath)) {
		candidate = filepath.Join(targetDir, stem+"_arena.mp4")
	}
	return candidate
}

// ResolveConcatOutputPath determines the safe output MP4 path for concat mode.
func ResolveConcatOutputPath(firstFilePath, sourcePath string, isDir bool, outputDir, outputName string) string {
	var targetDir string
	if strings.TrimSpace(outputDir) != "" {
		targetDir = filepath.Clean(outputDir)
	} else if isDir {
		targetDir = filepath.Join(filepath.Clean(sourcePath), "output")
	} else {
		targetDir = filepath.Dir(firstFilePath)
	}

	name := filepath.Base(strings.TrimSpace(outputName))
	if name == "" || name == "." || name == ".." {
		name = "merged_arena.mp4"
	}
	if !strings.EqualFold(filepath.Ext(name), ".mp4") {
		name += ".mp4"
	}
	return filepath.Join(targetDir, name)
}

func maybeCreateMask(geom Geometry, cfg config.ConvertSettings) (string, func(), error) {
	left, right := NeedsFeather(geom, cfg)
	if !left && !right {
		return "", func() {}, nil
	}
	tmp, err := os.CreateTemp("", "arena-mask-*.png")
	if err != nil {
		return "", func() {}, err
	}
	maskPath := tmp.Name()
	_ = tmp.Close()
	if err := WriteFeatherMask(maskPath, geom.InnerWidth, OutHeight, cfg.FeatherPx, left, right); err != nil {
		_ = os.Remove(maskPath)
		return "", func() {}, err
	}
	return maskPath, func() { _ = os.Remove(maskPath) }, nil
}

func buildAudioFadeFilter(fadeIn, fadeOut, duration float64) string {
	fIn, fOut := clampFades(fadeIn, fadeOut, duration)
	var parts []string
	if fIn > 0.05 {
		parts = append(parts, fmt.Sprintf("afade=t=in:st=0:d=%.2f", fIn))
	}
	if fOut > 0.05 && duration > fOut {
		parts = append(parts, fmt.Sprintf("afade=t=out:st=%.3f:d=%.2f", duration-fOut, fOut))
	}
	return strings.Join(parts, ",")
}

func pct(done, total int) float64 {
	if total <= 0 {
		return 0
	}
	return (float64(done) / float64(total)) * 100.0
}

type tailBuffer struct {
	limit int
	buf   []byte
}

func (b *tailBuffer) Write(p []byte) (int, error) {
	b.buf = append(b.buf, p...)
	if len(b.buf) > b.limit {
		b.buf = append([]byte(nil), b.buf[len(b.buf)-b.limit:]...)
	}
	return len(p), nil
}

func (b *tailBuffer) String() string {
	return string(bytes.TrimSpace(b.buf))
}

var _ io.Writer = (*tailBuffer)(nil)
