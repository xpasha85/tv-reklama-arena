package media

import (
	"slices"
	"testing"
)

func TestSelectEncoder(t *testing.T) {
	nv := EncoderInfo{Codec: "h264_nvenc", Label: "NVIDIA NVENC", Hardware: true}
	if got := SelectEncoder("auto", nv); got.Codec != "h264_nvenc" {
		t.Fatalf("expected h264_nvenc, got %+v", got)
	}
	if got := SelectEncoder("cpu", nv); got.Codec != "libx264" || got.Hardware {
		t.Fatalf("expected cpu libx264, got %+v", got)
	}
	if got := SelectEncoder("auto", CPUEncoder()); got.Codec != "libx264" {
		t.Fatalf("expected fallback libx264, got %+v", got)
	}
}

func TestVideoEncoderArgsAlwaysIncludeYUV420P(t *testing.T) {
	codecs := []EncoderInfo{
		CPUEncoder(),
		{Codec: "h264_nvenc", Hardware: true},
		{Codec: "h264_qsv", Hardware: true},
		{Codec: "h264_amf", Hardware: true},
		{Codec: "h264_videotoolbox", Hardware: true},
	}
	for _, enc := range codecs {
		for _, prof := range []string{"final", "segment"} {
			args := VideoEncoderArgs(enc, prof)
			if !slices.Contains(args, "yuv420p") {
				t.Fatalf("%s/%s missing yuv420p: %v", enc.Codec, prof, args)
			}
			if !slices.Contains(args, enc.Codec) {
				t.Fatalf("%s/%s missing codec flag: %v", enc.Codec, prof, args)
			}
		}
	}
}
