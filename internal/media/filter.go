package media

import (
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"strings"

	"arena-converter/internal/config"
)

// Geometry describes the placement of the foreground video inside 1920x1080.
type Geometry struct {
	InnerWidth int  `json:"innerWidth"`
	XOffset    int  `json:"xOffset"`
	Ultrawide  bool `json:"ultrawide"`
}

// ComputeGeometry computes even-aligned foreground width and horizontal offset.
func ComputeGeometry(aspect float64, pos int) Geometry {
	if aspect >= UltrawideThreshold {
		return Geometry{InnerWidth: OutWidth, XOffset: 0, Ultrawide: true}
	}
	if aspect <= 0 {
		aspect = 16.0 / 9.0
	}
	if pos < -100 {
		pos = -100
	} else if pos > 100 {
		pos = 100
	}

	w := evenRound(float64(OutHeight) * aspect / Stretch)
	if w < 2 {
		w = 2
	} else if w > OutWidth {
		w = OutWidth
	}
	maxX := OutWidth - w
	x := evenRound((float64(pos+100) / 200.0) * float64(maxX))
	if x < 0 {
		x = 0
	} else if x > maxX {
		x = maxX
	}
	return Geometry{InnerWidth: w, XOffset: x, Ultrawide: false}
}

// WriteFeatherMask writes a 1-frame grayscale PNG alpha mask for edge feathering.
func WriteFeatherMask(path string, width, height, featherPx int, featherLeft, featherRight bool) error {
	if width <= 2 || height <= 0 {
		return fmt.Errorf("некорректный размер маски %dx%d", width, height)
	}
	eff := featherPx
	maxFeather := width/2 - 1
	if eff > maxFeather {
		eff = maxFeather
	}
	if eff < 0 {
		eff = 0
	}

	row0 := make([]byte, width)
	for x := 0; x < width; x++ {
		alpha := 1.0
		if eff > 0 {
			if featherLeft && x < eff {
				t := float64(x) / float64(eff)
				alpha = math.Min(alpha, smoothstep(t))
			}
			if featherRight && x >= width-eff {
				t := float64(width-1-x) / float64(eff)
				alpha = math.Min(alpha, smoothstep(t))
			}
		}
		v := math.Round(alpha * 255)
		if v < 0 {
			v = 0
		} else if v > 255 {
			v = 255
		}
		row0[x] = byte(v)
	}

	img := image.NewGray(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		copy(img.Pix[y*img.Stride:y*img.Stride+width], row0)
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(f, img); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return err
	}
	return f.Close()
}

// NeedsFeather reports whether a feather mask file is needed for the given geometry and settings.
func NeedsFeather(geom Geometry, cfg config.ConvertSettings) (left, right bool) {
	if geom.Ultrawide || cfg.FeatherPx <= 0 {
		return false, false
	}
	left = geom.XOffset > 0
	right = geom.XOffset+geom.InnerWidth < OutWidth
	return left, right
}

// BuildVideoFilterGraph builds the FFmpeg -filter_complex graph ending in [vout].
func BuildVideoFilterGraph(geom Geometry, cfg config.ConvertSettings, hasMask bool, fadeIn, fadeOut, duration float64) string {
	return BuildVideoFilterGraphWithLayers(geom, cfg, hasMask, nil, 0, fadeIn, fadeOut, duration)
}

// BuildVideoFilterGraphWithLayers builds the FFmpeg -filter_complex graph with optional image/text overlay layers.
func BuildVideoFilterGraphWithLayers(geom Geometry, cfg config.ConvertSettings, hasMask bool, layers []PreparedLayer, firstLayerInputIdx int, fadeIn, fadeOut, duration float64) string {
	var parts []string

	if geom.Ultrawide {
		parts = append(parts, fmt.Sprintf("[0:v:0]fps=%d,setsar=1,scale=%d:%d,format=yuv420p[vbase]", OutFPS, OutWidth, OutHeight))
	} else if cfg.BgMode == "ambient" {
		sigma := float64(cfg.Blur) / 4.0
		b := float64(cfg.Brightness) / 100.0
		brightShift := (b - 1.0) / 2.0
		sat := float64(cfg.Saturation) / 100.0

		parts = append(parts, fmt.Sprintf("[0:v:0]fps=%d,setsar=1,split=2[vfg_raw][vbg_raw]", OutFPS))
		parts = append(parts, fmt.Sprintf("[vbg_raw]scale=480:270,gblur=sigma=%.2f,eq=contrast=%.3f:brightness=%.3f:saturation=%.3f,scale=%d:%d:flags=bilinear[bg]",
			sigma, b, brightShift, sat, OutWidth, OutHeight))

		fgChain := fmt.Sprintf("[vfg_raw]scale=%d:%d", geom.InnerWidth, OutHeight)
		if hasMask {
			parts = append(parts, fgChain+"[fg_s]")
			parts = append(parts, "[fg_s]format=rgba[fg_rgba]")
			parts = append(parts, "[1:v]format=gray[mask]")
			parts = append(parts, "[fg_rgba][mask]alphamerge[fg]")
		} else {
			parts = append(parts, fgChain+"[fg]")
		}
		parts = append(parts, fmt.Sprintf("[bg][fg]overlay=x=%d:y=0:shortest=1:format=auto,format=yuv420p[vbase]", geom.XOffset))
	} else {
		hex := "0x" + strings.TrimPrefix(cfg.BgColor, "#")
		parts = append(parts, fmt.Sprintf("color=c=%s:s=%dx%d:r=%d[bg]", hex, OutWidth, OutHeight, OutFPS))

		fgChain := fmt.Sprintf("[0:v:0]fps=%d,setsar=1,scale=%d:%d", OutFPS, geom.InnerWidth, OutHeight)
		if hasMask {
			parts = append(parts, fgChain+"[fg_s]")
			parts = append(parts, "[fg_s]format=rgba[fg_rgba]")
			parts = append(parts, "[1:v]format=gray[mask]")
			parts = append(parts, "[fg_rgba][mask]alphamerge[fg]")
		} else {
			parts = append(parts, fgChain+"[fg]")
		}
		parts = append(parts, fmt.Sprintf("[bg][fg]overlay=x=%d:y=0:shortest=1:format=auto,format=yuv420p[vbase]", geom.XOffset))
	}

	curStream := "vbase"
	for i, l := range layers {
		inIdx := firstLayerInputIdx + i
		var scaleExpr string
		if l.Type == "text" {
			scaleExpr = fmt.Sprintf("[%d:v]scale=w='min(%d,max(2,trunc(iw/%.4f/2)*2))':h='min(%d,ih)':flags=lanczos,format=rgba",
				inIdx, OutWidth, Stretch, OutHeight)
		} else {
			targetH := evenRound(float64(OutHeight) * float64(l.Scale) / 100.0)
			if targetH < 2 {
				targetH = 2
			} else if targetH > OutHeight {
				targetH = OutHeight
			}
			scaleExpr = fmt.Sprintf("[%d:v]scale=w='min(%d,max(2,trunc(iw*(%d/ih)/%.4f/2)*2))':h=%d:flags=lanczos,format=rgba",
				inIdx, OutWidth, targetH, Stretch, targetH)
		}
		if l.Opacity < 100 {
			scaleExpr += fmt.Sprintf(",colorchannelmixer=aa=%.3f", float64(l.Opacity)/100.0)
		}
		ovPad := fmt.Sprintf("ov_%d", i)
		nextStream := fmt.Sprintf("vl_%d", i)
		parts = append(parts, fmt.Sprintf("%s[%s]", scaleExpr, ovPad))
		parts = append(parts, fmt.Sprintf("[%s][%s]overlay=x='(W-w)*%.4f':y='(H-h)*%.4f':format=auto[%s]",
			curStream, ovPad, float64(l.X)/100.0, float64(l.Y)/100.0, nextStream))
		curStream = nextStream
	}
	if len(layers) > 0 {
		parts = append(parts, fmt.Sprintf("[%s]format=yuv420p[vcomp]", curStream))
		curStream = "vcomp"
	}

	fIn, fOut := clampFades(fadeIn, fadeOut, duration)
	var fadeFilters []string
	if fIn > 0.05 {
		fadeFilters = append(fadeFilters, fmt.Sprintf("fade=t=in:st=0:d=%.2f", fIn))
	}
	if fOut > 0.05 && duration > fOut {
		fadeFilters = append(fadeFilters, fmt.Sprintf("fade=t=out:st=%.3f:d=%.2f", duration-fOut, fOut))
	}
	if len(fadeFilters) > 0 {
		parts = append(parts, fmt.Sprintf("[%s]%s[vout]", curStream, strings.Join(fadeFilters, ",")))
	} else {
		parts = append(parts, fmt.Sprintf("[%s]null[vout]", curStream))
	}

	return strings.Join(parts, ";")
}

func clampFades(fadeIn, fadeOut, duration float64) (float64, float64) {
	if duration <= 0.2 {
		return 0, 0
	}
	maxFade := duration/2 - 0.05
	if maxFade < 0 {
		maxFade = 0
	}
	if fadeIn > maxFade {
		fadeIn = maxFade
	}
	if fadeOut > maxFade {
		fadeOut = maxFade
	}
	if fadeIn < 0 {
		fadeIn = 0
	}
	if fadeOut < 0 {
		fadeOut = 0
	}
	return fadeIn, fadeOut
}

func evenRound(v float64) int {
	return int(math.Round(v/2.0)) * 2
}

func smoothstep(t float64) float64 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	return t * t * (3 - 2*t)
}
