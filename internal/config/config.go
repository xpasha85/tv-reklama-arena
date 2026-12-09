package config

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

var (
	ErrBuiltinPreset = errors.New("нельзя изменить или удалить встроенный пресет")
	ErrPresetName    = errors.New("укажите название пресета")
	ErrNotFound      = errors.New("пресет не найден")
)

// Layer represents an image (logo/QR) or text overlay composited on top of the frame.
type Layer struct {
	ID        string `json:"id"`
	Type      string `json:"type"` // "image" | "text"
	Enabled   bool   `json:"enabled"`
	Name      string `json:"name"`
	ImagePath string `json:"imagePath,omitempty"`
	Text       string `json:"text,omitempty"`
	FontFamily string `json:"fontFamily,omitempty"`
	FontSize   int    `json:"fontSize,omitempty"`
	TextColor string `json:"textColor,omitempty"`
	BgEnabled bool   `json:"bgEnabled,omitempty"`
	BgColor   string `json:"bgColor,omitempty"`
	BgOpacity int    `json:"bgOpacity,omitempty"`
	Bold      bool   `json:"bold,omitempty"`
	Align     string `json:"align,omitempty"` // "left" | "center" | "right"
	X         int    `json:"x"`               // 0..100 (% across width)
	Y         int    `json:"y"`               // 0..100 (% across height)
	Scale     int    `json:"scale"`           // 5..100 (% of frame height, used for image)
	Opacity   int    `json:"opacity"`         // 0..100
	TextPNG   string `json:"textPng,omitempty"` // transient data URL for text rendering, stripped on persist
}

// ConvertSettings holds all video conversion and layout parameters.
type ConvertSettings struct {
	BgMode     string  `json:"bgMode"`
	BgColor    string  `json:"bgColor"`
	FeatherPx  int     `json:"featherPx"`
	Blur       int     `json:"blur"`
	Brightness int     `json:"brightness"`
	Saturation int     `json:"saturation"`
	Position   int     `json:"position"`
	Mute       bool    `json:"mute"`
	Mode       string  `json:"mode"`
	FadeSec    float64 `json:"fadeSec"`
	XfadeSec   float64 `json:"xfadeSec"`
	OutputName string  `json:"outputName"`
	OutputDir  string  `json:"outputDir"`
	Overwrite  bool    `json:"overwrite"`
	Encoder    string  `json:"encoder"`
	Layers     []Layer `json:"layers"`
}

// Preset represents a named collection of conversion settings.
type Preset struct {
	Name     string          `json:"name"`
	Builtin  bool            `json:"builtin"`
	Settings ConvertSettings `json:"settings"`
}

// Config is persisted to config.json alongside the binary.
type Config struct {
	Theme       string          `json:"theme"`
	Settings    ConvertSettings `json:"settings"`
	UserPresets []Preset        `json:"userPresets"`
}

// Response is returned by config endpoints with built-in and user presets combined.
type Response struct {
	Theme    string          `json:"theme"`
	Settings ConvertSettings `json:"settings"`
	Presets  []Preset        `json:"presets"`
}

// DefaultSettings returns the default MVP settings.
func DefaultSettings() ConvertSettings {
	return ConvertSettings{
		BgMode:     "color",
		BgColor:    "#000000",
		FeatherPx:  40,
		Blur:       45,
		Brightness: 40,
		Saturation: 110,
		Position:   0,
		Mute:       true,
		Mode:       "batch",
		FadeSec:    0.4,
		XfadeSec:   0.5,
		OutputName: "merged_arena.mp4",
		OutputDir:  "",
		Overwrite:  false,
		Encoder:    "auto",
		Layers:     []Layer{},
	}
}

// DefaultConfig returns the initial configuration.
func DefaultConfig() Config {
	return Config{
		Theme:       "system",
		Settings:    DefaultSettings(),
		UserPresets: []Preset{},
	}
}

// BuiltinPresets returns the undeletable built-in presets.
func BuiltinPresets() []Preset {
	blackSoft := DefaultSettings()

	ambientDark := DefaultSettings()
	ambientDark.BgMode = "ambient"

	concatAmbient := DefaultSettings()
	concatAmbient.BgMode = "ambient"
	concatAmbient.Mode = "concat"
	concatAmbient.XfadeSec = 0.5
	concatAmbient.FadeSec = 0.4
	concatAmbient.OutputName = "merged_arena.mp4"

	return []Preset{
		{Name: "Чёрный мягкий", Builtin: true, Settings: blackSoft},
		{Name: "Ambient тёмный", Builtin: true, Settings: ambientDark},
		{Name: "Склейка (Ambient)", Builtin: true, Settings: concatAmbient},
	}
}

// Sanitize clamps all numeric fields and normalizes enum/hex values.
func (s *ConvertSettings) Sanitize() {
	if s.BgMode != "color" && s.BgMode != "ambient" {
		s.BgMode = "color"
	}
	if !isValidHexColor(s.BgColor) {
		s.BgColor = "#000000"
	} else {
		s.BgColor = strings.ToLower(s.BgColor)
	}
	s.FeatherPx = clampInt(s.FeatherPx, 0, 160)
	s.Blur = clampInt(s.Blur, 10, 80)
	s.Brightness = clampInt(s.Brightness, 10, 100)
	s.Saturation = clampInt(s.Saturation, 0, 200)
	s.Position = clampInt(s.Position, -100, 100)
	if s.Mode != "batch" && s.Mode != "concat" {
		s.Mode = "batch"
	}
	s.FadeSec = clampFloat(round1(s.FadeSec), 0, 2.0)
	s.XfadeSec = clampFloat(round1(s.XfadeSec), 0.2, 2.0)
	s.OutputName = strings.TrimSpace(s.OutputName)
	if s.OutputName == "" {
		s.OutputName = "merged_arena.mp4"
	}
	s.OutputDir = strings.TrimSpace(s.OutputDir)
	if s.Encoder != "auto" && s.Encoder != "cpu" {
		s.Encoder = "auto"
	}
	cleanLayers := make([]Layer, 0, len(s.Layers))
	for _, l := range s.Layers {
		if l.Type != "image" && l.Type != "text" {
			continue
		}
		l.ID = strings.TrimSpace(l.ID)
		l.Name = strings.TrimSpace(l.Name)
		l.ImagePath = strings.TrimSpace(l.ImagePath)
		l.FontFamily = strings.TrimSpace(l.FontFamily)
		if l.FontFamily == "" {
			l.FontFamily = "Montserrat"
		}
		if l.FontSize == 0 {
			l.FontSize = 54
		}
		l.FontSize = clampInt(l.FontSize, 20, 180)
		if !isValidHexColor(l.TextColor) {
			l.TextColor = "#ffffff"
		} else {
			l.TextColor = strings.ToLower(l.TextColor)
		}
		if !isValidHexColor(l.BgColor) {
			l.BgColor = "#000000"
		} else {
			l.BgColor = strings.ToLower(l.BgColor)
		}
		l.BgOpacity = clampInt(l.BgOpacity, 0, 100)
		if l.Align != "left" && l.Align != "center" && l.Align != "right" {
			l.Align = "center"
		}
		l.X = clampInt(l.X, 0, 100)
		l.Y = clampInt(l.Y, 0, 100)
		if l.Scale == 0 {
			l.Scale = 35
		}
		l.Scale = clampInt(l.Scale, 5, 100)
		l.Opacity = clampInt(l.Opacity, 0, 100)
		cleanLayers = append(cleanLayers, l)
	}
	s.Layers = cleanLayers
}

// StripTransient clears transient render payloads (like TextPNG) before saving to disk.
func (s *ConvertSettings) StripTransient() {
	for i := range s.Layers {
		s.Layers[i].TextPNG = ""
	}
}

// Sanitize normalizes Config fields and user presets.
func (c *Config) Sanitize() {
	if c.Theme != "system" && c.Theme != "dark" && c.Theme != "light" {
		c.Theme = "system"
	}
	c.Settings.Sanitize()
	clean := make([]Preset, 0, len(c.UserPresets))
	for _, p := range c.UserPresets {
		name := strings.TrimSpace(p.Name)
		if name == "" || isBuiltinName(name) {
			continue
		}
		p.Name = name
		p.Builtin = false
		p.Settings.Sanitize()
		clean = append(clean, p)
	}
	c.UserPresets = clean
}

// DefaultPath returns portable config.json next to the executable (or cwd under `go run`).
func DefaultPath() string {
	exe, err := os.Executable()
	if err != nil {
		return "config.json"
	}
	tmp := filepath.Clean(os.TempDir())
	cleanExe := filepath.Clean(exe)
	if strings.HasPrefix(cleanExe, tmp) || strings.Contains(cleanExe, string(filepath.Separator)+"go-build") {
		if cwd, err := os.Getwd(); err == nil {
			return filepath.Join(cwd, "config.json")
		}
		return "config.json"
	}
	return filepath.Join(filepath.Dir(cleanExe), "config.json")
}

// Store manages thread-safe loading and saving of Config.
type Store struct {
	mu   sync.Mutex
	path string
	cfg  Config
}

// NewStore loads config from path or initializes defaults in memory.
func NewStore(path string) (*Store, error) {
	if path == "" {
		path = DefaultPath()
	}
	s := &Store{
		path: path,
		cfg:  DefaultConfig(),
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, err
	}
	cfg := DefaultConfig()
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	cfg.Sanitize()
	s.cfg = cfg
	return s, nil
}

// Response returns a thread-safe snapshot of settings and all presets.
func (s *Store) Response() Response {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.responseLocked()
}

func (s *Store) responseLocked() Response {
	builtins := BuiltinPresets()
	presets := make([]Preset, 0, len(builtins)+len(s.cfg.UserPresets))
	presets = append(presets, builtins...)
	presets = append(presets, s.cfg.UserPresets...)
	return Response{
		Theme:    s.cfg.Theme,
		Settings: s.cfg.Settings,
		Presets:  presets,
	}
}

// Update saves theme and settings atomically.
func (s *Store) Update(theme string, settings ConvertSettings) (Response, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	next := s.cfg
	if theme != "" {
		next.Theme = theme
	}
	next.Settings = settings
	next.Sanitize()
	next.Settings.StripTransient()

	if err := s.writeLocked(next); err != nil {
		return Response{}, err
	}
	s.cfg = next
	return s.responseLocked(), nil
}

// SavePreset creates or updates a user preset.
func (s *Store) SavePreset(name string, settings ConvertSettings) (Response, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	name = strings.TrimSpace(name)
	if name == "" {
		return Response{}, ErrPresetName
	}
	if isBuiltinName(name) {
		return Response{}, ErrBuiltinPreset
	}

	settings.Sanitize()
	settings.StripTransient()
	next := s.cfg
	next.UserPresets = append([]Preset(nil), s.cfg.UserPresets...)

	replaced := false
	for i := range next.UserPresets {
		if strings.EqualFold(next.UserPresets[i].Name, name) {
			next.UserPresets[i] = Preset{Name: name, Builtin: false, Settings: settings}
			replaced = true
			break
		}
	}
	if !replaced {
		next.UserPresets = append(next.UserPresets, Preset{Name: name, Builtin: false, Settings: settings})
	}
	next.Sanitize()

	if err := s.writeLocked(next); err != nil {
		return Response{}, err
	}
	s.cfg = next
	return s.responseLocked(), nil
}

// DeletePreset deletes a user preset by name.
func (s *Store) DeletePreset(name string) (Response, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	name = strings.TrimSpace(name)
	if name == "" {
		return Response{}, ErrPresetName
	}
	if isBuiltinName(name) {
		return Response{}, ErrBuiltinPreset
	}

	next := s.cfg
	filtered := make([]Preset, 0, len(s.cfg.UserPresets))
	found := false
	for _, p := range s.cfg.UserPresets {
		if strings.EqualFold(p.Name, name) {
			found = true
			continue
		}
		filtered = append(filtered, p)
	}
	if !found {
		return Response{}, ErrNotFound
	}
	next.UserPresets = filtered
	if err := s.writeLocked(next); err != nil {
		return Response{}, err
	}
	s.cfg = next
	return s.responseLocked(), nil
}

func (s *Store) writeLocked(cfg Config) error {
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmpFile, err := os.CreateTemp(dir, ".config-*.json.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmpFile.Name()
	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		_ = os.Remove(tmpPath)
		return err
	}
	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return os.Rename(tmpPath, s.path)
}

func isBuiltinName(name string) bool {
	for _, p := range BuiltinPresets() {
		if strings.EqualFold(p.Name, name) {
			return true
		}
	}
	return false
}

func isValidHexColor(s string) bool {
	if len(s) != 7 || s[0] != '#' {
		return false
	}
	for i := 1; i < 7; i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

func clampInt(v, minV, maxV int) int {
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}

func clampFloat(v, minV, maxV float64) float64 {
	if math.IsNaN(v) || v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}

func round1(v float64) float64 {
	if math.IsNaN(v) {
		return 0
	}
	return math.Round(v*10) / 10
}
