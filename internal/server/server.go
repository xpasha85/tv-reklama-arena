package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"arena-converter/internal/config"
	"arena-converter/internal/dialog"
	"arena-converter/internal/media"
	"arena-converter/web"
)

// Server exposes the REST API, SSE stream, and embedded web UI.
type Server struct {
	store   *config.Store
	bins    media.Binaries
	mux     *http.ServeMux
	version string

	encoderMu   sync.RWMutex
	hwEncoder   media.EncoderInfo
	encoderDone chan struct{}

	previewMu     sync.Mutex
	previewCancel context.CancelFunc

	clipMu          sync.Mutex
	clipCancel      context.CancelFunc
	previewClipPath string

	jobMu      sync.Mutex
	jobRunning bool
	jobCancel  context.CancelFunc

	sseMu   sync.Mutex
	clients map[chan []byte]struct{}
}

// New constructs a configured Server.
func New(store *config.Store, bins media.Binaries) *Server {
	s := &Server{
		store:           store,
		bins:            bins,
		mux:             http.NewServeMux(),
		version:         "dev",
		hwEncoder:       media.CPUEncoder(),
		encoderDone:     make(chan struct{}),
		previewClipPath: filepath.Join(os.TempDir(), fmt.Sprintf("arena-preview-%d.mp4", os.Getpid())),
		clients:         make(map[chan []byte]struct{}),
	}
	go func() {
		enc := media.DetectHardwareEncoder(context.Background(), bins.FFmpeg)
		s.encoderMu.Lock()
		s.hwEncoder = enc
		s.encoderMu.Unlock()
		close(s.encoderDone)
	}()
	s.routes()
	return s
}

// SetVersion sets the build version reported by /api/health and /api/system.
func (s *Server) SetVersion(v string) {
	if v != "" {
		s.version = v
	}
}

// DetectedEncoder waits for background GPU probe to finish and returns the best available encoder.
func (s *Server) DetectedEncoder() media.EncoderInfo {
	<-s.encoderDone
	s.encoderMu.RLock()
	defer s.encoderMu.RUnlock()
	return s.hwEncoder
}

// IsJobRunning reports whether a conversion job is currently active.
func (s *Server) IsJobRunning() bool {
	s.jobMu.Lock()
	defer s.jobMu.Unlock()
	return s.jobRunning
}

// Handler returns the HTTP handler.
func (s *Server) Handler() http.Handler {
	return s.mux
}

// Close cancels running jobs and cleans up temporary preview files.
func (s *Server) Close() {
	s.previewMu.Lock()
	if s.previewCancel != nil {
		s.previewCancel()
	}
	s.previewMu.Unlock()

	s.clipMu.Lock()
	if s.clipCancel != nil {
		s.clipCancel()
	}
	clipPath := s.previewClipPath
	s.clipMu.Unlock()

	s.jobMu.Lock()
	if s.jobCancel != nil {
		s.jobCancel()
	}
	s.jobMu.Unlock()

	_ = os.Remove(clipPath)
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/system", s.handleSystem)
	s.mux.HandleFunc("GET /api/config", s.handleGetConfig)
	s.mux.HandleFunc("PUT /api/config", s.handlePutConfig)
	s.mux.HandleFunc("POST /api/presets", s.handleSavePreset)
	s.mux.HandleFunc("DELETE /api/presets/{name}", s.handleDeletePreset)
	s.mux.HandleFunc("POST /api/dialog/folder", s.handleDialogFolder)
	s.mux.HandleFunc("POST /api/dialog/file", s.handleDialogFile)
	s.mux.HandleFunc("POST /api/reveal", s.handleReveal)
	s.mux.HandleFunc("POST /api/scan", s.handleScan)
	s.mux.HandleFunc("POST /api/preview/frame", s.handlePreviewFrame)
	s.mux.HandleFunc("POST /api/preview/clip", s.handlePreviewClip)
	s.mux.HandleFunc("GET /api/preview/clip-file", s.handlePreviewClipFile)
	s.mux.HandleFunc("POST /api/jobs/start", s.handleStartJob)
	s.mux.HandleFunc("POST /api/jobs/cancel", s.handleCancelJob)
	s.mux.HandleFunc("GET /api/events", s.handleEvents)
	s.mux.Handle("GET /", http.FileServer(http.FS(web.Assets)))
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "version": s.version})
}

func (s *Server) handleSystem(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"version": s.version,
		"encoder": s.DetectedEncoder(),
	})
}

func (s *Server) handleReveal(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Path string `json:"path"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := dialog.RevealPath(body.Path); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleGetConfig(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.store.Response())
}

func (s *Server) handlePutConfig(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Theme    string                 `json:"theme"`
		Settings config.ConvertSettings `json:"settings"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	resp, err := s.store.Update(body.Theme, body.Settings)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleSavePreset(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name     string                 `json:"name"`
		Settings config.ConvertSettings `json:"settings"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	resp, err := s.store.SavePreset(body.Name, body.Settings)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, config.ErrPresetName) || errors.Is(err, config.ErrBuiltinPreset) {
			status = http.StatusBadRequest
		}
		writeError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleDeletePreset(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	resp, err := s.store.DeletePreset(name)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, config.ErrPresetName) || errors.Is(err, config.ErrBuiltinPreset) {
			status = http.StatusBadRequest
		} else if errors.Is(err, config.ErrNotFound) {
			status = http.StatusNotFound
		}
		writeError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleDialogFolder(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Title string `json:"title"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	p, err := dialog.PickFolder(body.Title)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"path": p})
}

func (s *Server) handleDialogFile(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Title string `json:"title"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	p, err := dialog.PickFile(body.Title)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"path": p})
}

func (s *Server) handleScan(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Path string `json:"path"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	files, isDir, err := media.Scan(r.Context(), s.bins.FFprobe, body.Path)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	abs, _ := filepath.Abs(body.Path)
	if abs == "" {
		abs = body.Path
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"path":  abs,
		"isDir": isDir,
		"files": files,
	})
}

func (s *Server) handlePreviewFrame(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Path     string                 `json:"path"`
		Time     float64                `json:"time"`
		Settings config.ConvertSettings `json:"settings"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if body.Path == "" {
		writeError(w, http.StatusBadRequest, "укажите файл для превью")
		return
	}

	s.previewMu.Lock()
	if s.previewCancel != nil {
		s.previewCancel()
	}
	ctx, cancel := context.WithCancel(r.Context())
	s.previewCancel = cancel
	s.previewMu.Unlock()
	defer cancel()

	jpg, geom, err := media.RenderPreviewFrame(ctx, s.bins, body.Path, body.Time, body.Settings)
	if err != nil {
		if errors.Is(err, context.Canceled) || ctx.Err() != nil {
			w.WriteHeader(499)
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Arena-Inner-Width", strconv.Itoa(geom.InnerWidth))
	w.Header().Set("X-Arena-X-Offset", strconv.Itoa(geom.XOffset))
	w.Header().Set("X-Arena-Ultrawide", strconv.FormatBool(geom.Ultrawide))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(jpg)
}

func (s *Server) handlePreviewClip(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Path     string                 `json:"path"`
		Time     float64                `json:"time"`
		Settings config.ConvertSettings `json:"settings"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if body.Path == "" {
		writeError(w, http.StatusBadRequest, "укажите файл для превью")
		return
	}

	s.clipMu.Lock()
	if s.clipCancel != nil {
		s.clipCancel()
	}
	ctx, cancel := context.WithCancel(r.Context())
	s.clipCancel = cancel
	outPath := s.previewClipPath
	s.clipMu.Unlock()
	defer cancel()

	geom, err := media.RenderPreviewClip(ctx, s.bins, body.Path, body.Time, body.Settings, outPath)
	if err != nil {
		if errors.Is(err, context.Canceled) || ctx.Err() != nil {
			w.WriteHeader(499)
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"url":      fmt.Sprintf("/api/preview/clip-file?v=%d", time.Now().UnixNano()),
		"geometry": geom,
	})
}

func (s *Server) handlePreviewClipFile(w http.ResponseWriter, r *http.Request) {
	s.clipMu.Lock()
	clipPath := s.previewClipPath
	s.clipMu.Unlock()

	if _, err := os.Stat(clipPath); err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	http.ServeFile(w, r, clipPath)
}

func (s *Server) handleStartJob(w http.ResponseWriter, r *http.Request) {
	var req media.JobRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if len(req.Files) == 0 {
		writeError(w, http.StatusBadRequest, "нет файлов для обработки")
		return
	}
	req.Settings.Sanitize()

	// Fill missing probe fields if an API caller supplied only file paths.
	for i := range req.Files {
		if req.Files[i].Width <= 0 || req.Files[i].Height <= 0 || req.Files[i].Duration <= 0 {
			probed, err := media.ProbeFile(r.Context(), s.bins.FFprobe, req.Files[i].Path)
			if err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
			req.Files[i] = probed
		}
	}

	s.jobMu.Lock()
	if s.jobRunning {
		s.jobMu.Unlock()
		writeError(w, http.StatusConflict, "обработка уже выполняется")
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.jobRunning = true
	s.jobCancel = cancel
	s.jobMu.Unlock()

	req.JobID = fmt.Sprintf("job-%d", time.Now().UnixNano())
	req.Encoder = media.SelectEncoder(req.Settings.Encoder, s.DetectedEncoder())

	go func() {
		defer func() {
			cancel()
			s.jobMu.Lock()
			s.jobRunning = false
			s.jobCancel = nil
			s.jobMu.Unlock()
		}()

		if req.Settings.Mode == "concat" {
			media.RunConcat(ctx, s.bins, req, s.broadcastEvent)
		} else {
			media.RunBatch(ctx, s.bins, req, s.broadcastEvent)
		}
	}()

	writeJSON(w, http.StatusOK, map[string]string{"jobId": req.JobID})
}

func (s *Server) handleCancelJob(w http.ResponseWriter, _ *http.Request) {
	s.jobMu.Lock()
	cancel := s.jobCancel
	s.jobMu.Unlock()

	if cancel != nil {
		cancel()
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch := make(chan []byte, 64)
	s.sseMu.Lock()
	s.clients[ch] = struct{}{}
	s.sseMu.Unlock()

	defer func() {
		s.sseMu.Lock()
		delete(s.clients, ch)
		s.sseMu.Unlock()
	}()

	_, _ = fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()

	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case msg := <-ch:
			_, _ = fmt.Fprintf(w, "data: %s\n\n", msg)
			flusher.Flush()
		case <-ticker.C:
			_, _ = fmt.Fprint(w, ": ping\n\n")
			flusher.Flush()
		}
	}
}

func (s *Server) broadcastEvent(ev media.JobEvent) {
	payload, err := json.Marshal(ev)
	if err != nil {
		return
	}
	s.sseMu.Lock()
	for ch := range s.clients {
		select {
		case ch <- payload:
		default:
			// Drop stale frame progress for slow client to avoid blocking ffmpeg.
		}
	}
	s.sseMu.Unlock()
}

func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("некорректный JSON: %w", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
