package media

import (
	"strings"
	"testing"

	"arena-converter/internal/config"
)

func TestBuildVideoFilterGraphWithLayers(t *testing.T) {
	cfg := config.DefaultSettings()
	geom := ComputeGeometry(16.0/9.0, 0)
	layers := []PreparedLayer{
		{InputPath: "/tmp/logo.png", Type: "image", X: 96, Y: 10, Scale: 25, Opacity: 85},
		{InputPath: "/tmp/text.png", Type: "text", X: 4, Y: 50, Scale: 100, Opacity: 100},
	}

	graph := BuildVideoFilterGraphWithLayers(geom, cfg, true, layers, 2, 0.4, 0.4, 10.0)

	if !strings.Contains(graph, "[2:v]scale=w=") {
		t.Fatalf("missing image layer input [2:v]: %s", graph)
	}
	if !strings.Contains(graph, "colorchannelmixer=aa=0.850") {
		t.Fatalf("missing opacity filter for 85%% layer: %s", graph)
	}
	if !strings.Contains(graph, "[3:v]scale=w=") {
		t.Fatalf("missing text layer input [3:v]: %s", graph)
	}
	if !strings.Contains(graph, "overlay=x='(W-w)*0.9600':y='(H-h)*0.1000'") {
		t.Fatalf("missing normalized overlay position: %s", graph)
	}
	if !strings.Contains(graph, "[vout]") {
		t.Fatalf("missing [vout] terminal pad: %s", graph)
	}
}
