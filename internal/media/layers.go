package media

import (
	"encoding/base64"
	"fmt"
	"os"
	"strings"

	"arena-converter/internal/config"
)

// PreparedLayer is a validated overlay layer ready to be passed as an FFmpeg input.
type PreparedLayer struct {
	InputPath string
	Type      string // "image" | "text"
	X         int
	Y         int
	Scale     int
	Opacity   int
}

// PrepareLayers validates image paths and decodes transient text PNGs into temp files.
func PrepareLayers(layers []config.Layer) ([]PreparedLayer, func(), error) {
	if len(layers) == 0 {
		return nil, func() {}, nil
	}

	var tempFiles []string
	cleanup := func() {
		for _, p := range tempFiles {
			_ = os.Remove(p)
		}
	}

	prepared := make([]PreparedLayer, 0, len(layers))
	for _, l := range layers {
		if !l.Enabled || l.Opacity <= 0 {
			continue
		}
		switch l.Type {
		case "image":
			if l.ImagePath == "" {
				continue
			}
			st, err := os.Stat(l.ImagePath)
			if err != nil || st.IsDir() {
				cleanup()
				return nil, func() {}, fmt.Errorf("не найден файл изображения слоя: %s", l.ImagePath)
			}
			prepared = append(prepared, PreparedLayer{
				InputPath: l.ImagePath,
				Type:      "image",
				X:         l.X,
				Y:         l.Y,
				Scale:     l.Scale,
				Opacity:   l.Opacity,
			})
		case "text":
			if strings.TrimSpace(l.Text) == "" || l.TextPNG == "" {
				continue
			}
			raw, err := decodePNGDataURL(l.TextPNG)
			if err != nil {
				cleanup()
				return nil, func() {}, fmt.Errorf("ошибка текстового слоя: %w", err)
			}
			tmp, err := os.CreateTemp("", "arena-text-layer-*.png")
			if err != nil {
				cleanup()
				return nil, func() {}, err
			}
			tmpPath := tmp.Name()
			if _, err := tmp.Write(raw); err != nil {
				_ = tmp.Close()
				_ = os.Remove(tmpPath)
				cleanup()
				return nil, func() {}, err
			}
			if err := tmp.Close(); err != nil {
				_ = os.Remove(tmpPath)
				cleanup()
				return nil, func() {}, err
			}
			tempFiles = append(tempFiles, tmpPath)
			prepared = append(prepared, PreparedLayer{
				InputPath: tmpPath,
				Type:      "text",
				X:         l.X,
				Y:         l.Y,
				Scale:     100,
				Opacity:   l.Opacity,
			})
		}
	}

	return prepared, cleanup, nil
}

func decodePNGDataURL(dataURL string) ([]byte, error) {
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(dataURL, prefix) {
		return nil, fmt.Errorf("ожидался PNG data URL")
	}
	b64 := strings.TrimPrefix(dataURL, prefix)
	return base64.StdEncoding.DecodeString(b64)
}
