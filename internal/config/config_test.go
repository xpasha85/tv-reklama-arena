package config

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestStoreDefaultsAndClamping(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	store, err := NewStore(path)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}

	resp := store.Response()
	if resp.Theme != "system" {
		t.Fatalf("expected system theme, got %q", resp.Theme)
	}
	if len(resp.Presets) != 3 {
		t.Fatalf("expected 3 builtin presets, got %d", len(resp.Presets))
	}

	s := DefaultSettings()
	s.BgMode = "invalid"
	s.BgColor = "nope"
	s.FeatherPx = 999
	s.Blur = 1
	s.Brightness = 200
	s.Saturation = -10
	s.Position = -500
	s.Mode = "other"
	s.FadeSec = 5.0
	s.XfadeSec = 0.01
	s.OutputName = "   "

	updated, err := store.Update("dark", s)
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if updated.Theme != "dark" {
		t.Fatalf("expected dark theme, got %q", updated.Theme)
	}
	got := updated.Settings
	if got.BgMode != "color" || got.BgColor != "#000000" || got.FeatherPx != 160 || got.Blur != 10 ||
		got.Brightness != 100 || got.Saturation != 0 || got.Position != -100 || got.Mode != "batch" ||
		got.FadeSec != 2.0 || got.XfadeSec != 0.2 || got.OutputName != "merged_arena.mp4" {
		t.Fatalf("unexpected sanitized settings: %+v", got)
	}

	// Reload from disk
	reloaded, err := NewStore(path)
	if err != nil {
		t.Fatalf("reload failed: %v", err)
	}
	if reloaded.Response().Theme != "dark" || reloaded.Response().Settings.FeatherPx != 160 {
		t.Fatalf("persisted config mismatch: %+v", reloaded.Response())
	}
}

func TestPresetsAndBuiltinProtection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	store, err := NewStore(path)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}

	if _, err := store.SavePreset("Чёрный мягкий", DefaultSettings()); !errors.Is(err, ErrBuiltinPreset) {
		t.Fatalf("expected ErrBuiltinPreset on overwrite, got %v", err)
	}
	if _, err := store.DeletePreset("Ambient тёмный"); !errors.Is(err, ErrBuiltinPreset) {
		t.Fatalf("expected ErrBuiltinPreset on delete, got %v", err)
	}

	custom := DefaultSettings()
	custom.BgColor = "#112233"
	resp, err := store.SavePreset("Мой пресет", custom)
	if err != nil {
		t.Fatalf("SavePreset failed: %v", err)
	}
	if len(resp.Presets) != 4 || resp.Presets[3].Name != "Мой пресет" || resp.Presets[3].Builtin {
		t.Fatalf("unexpected presets after save: %+v", resp.Presets)
	}

	resp, err = store.DeletePreset("Мой пресет")
	if err != nil {
		t.Fatalf("DeletePreset failed: %v", err)
	}
	if len(resp.Presets) != 3 {
		t.Fatalf("expected 3 presets after delete, got %d", len(resp.Presets))
	}
	if _, err := store.DeletePreset("Мой пресет"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
