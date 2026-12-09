package media

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"arena-converter/internal/config"
)

func TestComputeGeometry(t *testing.T) {
	// 16:9 centered
	g := ComputeGeometry(16.0/9.0, 0)
	if g.Ultrawide || g.InnerWidth != 1116 || g.XOffset != 402 {
		t.Fatalf("16:9 center mismatch: %+v", g)
	}
	// 16:9 left and right
	gLeft := ComputeGeometry(16.0/9.0, -100)
	if gLeft.XOffset != 0 {
		t.Fatalf("16:9 left expected 0, got %d", gLeft.XOffset)
	}
	gRight := ComputeGeometry(16.0/9.0, 100)
	if gRight.XOffset != 804 || gRight.XOffset+gRight.InnerWidth != 1920 {
		t.Fatalf("16:9 right mismatch: %+v", gRight)
	}
	// 4:3, 1:1, 9:16 must all have even dimensions
	for _, aspect := range []float64{4.0 / 3.0, 1.0, 9.0 / 16.0} {
		for _, pos := range []int{-100, -33, 0, 50, 100} {
			ga := ComputeGeometry(aspect, pos)
			if ga.InnerWidth%2 != 0 || ga.XOffset%2 != 0 {
				t.Fatalf("odd geometry for aspect=%v pos=%d: %+v", aspect, pos, ga)
			}
			if ga.XOffset < 0 || ga.XOffset+ga.InnerWidth > OutWidth {
				t.Fatalf("out of bounds geometry: %+v", ga)
			}
		}
	}
	// Ultrawide
	uw := ComputeGeometry(2704.0/884.0, 42)
	if !uw.Ultrawide || uw.InnerWidth != 1920 || uw.XOffset != 0 {
		t.Fatalf("ultrawide mismatch: %+v", uw)
	}
}

func TestWriteFeatherMask(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mask.png")
	if err := WriteFeatherMask(path, 200, 100, 40, false, true); err != nil {
		t.Fatalf("WriteFeatherMask failed: %v", err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open mask: %v", err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatalf("decode png: %v", err)
	}
	b := img.Bounds()
	if b.Dx() != 200 || b.Dy() != 100 {
		t.Fatalf("unexpected bounds: %v", b)
	}
	// Left edge should be opaque (255) because featherLeft=false
	r, _, _, _ := img.At(0, 50).RGBA()
	if r>>8 != 255 {
		t.Fatalf("expected left edge 255, got %d", r>>8)
	}
	// Right edge should be transparent (0) because featherRight=true
	r2, _, _, _ := img.At(199, 50).RGBA()
	if r2>>8 != 0 {
		t.Fatalf("expected right edge 0, got %d", r2>>8)
	}
	// Center should be opaque (255)
	r3, _, _, _ := img.At(100, 50).RGBA()
	if r3>>8 != 255 {
		t.Fatalf("expected center 255, got %d", r3>>8)
	}
}

func TestBuildVideoFilterGraph(t *testing.T) {
	cfg := config.DefaultSettings()
	geom := ComputeGeometry(16.0/9.0, 0)

	gColor := BuildVideoFilterGraph(geom, cfg, true, 0.4, 0.4, 10.0)
	if !strings.Contains(gColor, "[0:v:0]") || !strings.Contains(gColor, "alphamerge") || !strings.Contains(gColor, "color=c=0x000000") {
		t.Fatalf("unexpected color graph: %s", gColor)
	}

	cfg.BgMode = "ambient"
	gAmbient := BuildVideoFilterGraph(geom, cfg, true, 0, 0, 10.0)
	if !strings.Contains(gAmbient, "gblur=") || !strings.Contains(gAmbient, "eq=contrast=0.400:brightness=-0.300:saturation=1.100") {
		t.Fatalf("unexpected ambient graph: %s", gAmbient)
	}

	gUW := BuildVideoFilterGraph(ComputeGeometry(3.06, 0), cfg, false, 0, 0, 10.0)
	if strings.Contains(gUW, "overlay=") || !strings.Contains(gUW, "scale=1920:1080") {
		t.Fatalf("unexpected ultrawide graph: %s", gUW)
	}
}
