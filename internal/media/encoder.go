package media

import (
	"context"
	"os/exec"
	"runtime"
	"time"
)

// EncoderInfo describes the H.264 video encoder used by FFmpeg.
type EncoderInfo struct {
	Codec    string `json:"codec"`
	Label    string `json:"label"`
	Hardware bool   `json:"hardware"`
}

// CPUEncoder returns the default software libx264 encoder.
func CPUEncoder() EncoderInfo {
	return EncoderInfo{
		Codec:    "libx264",
		Label:    "CPU (x264)",
		Hardware: false,
	}
}

// SelectEncoder picks hardware or CPU encoder according to user preference ("auto" | "cpu").
func SelectEncoder(pref string, detected EncoderInfo) EncoderInfo {
	if pref == "cpu" || !detected.Hardware || detected.Codec == "" {
		return CPUEncoder()
	}
	return detected
}

// DetectHardwareEncoder probes available GPU H.264 encoders by encoding a tiny 1-frame test clip.
func DetectHardwareEncoder(ctx context.Context, ffmpegPath string) EncoderInfo {
	if ffmpegPath == "" {
		return CPUEncoder()
	}
	candidates := hardwareCandidates(runtime.GOOS)
	for _, cand := range candidates {
		if ctx.Err() != nil {
			break
		}
		if probeEncoder(ctx, ffmpegPath, cand.Codec) {
			return cand
		}
	}
	return CPUEncoder()
}

func hardwareCandidates(goos string) []EncoderInfo {
	switch goos {
	case "windows":
		return []EncoderInfo{
			{Codec: "h264_nvenc", Label: "NVIDIA NVENC", Hardware: true},
			{Codec: "h264_qsv", Label: "Intel QuickSync", Hardware: true},
			{Codec: "h264_amf", Label: "AMD AMF", Hardware: true},
		}
	case "darwin":
		return []EncoderInfo{
			{Codec: "h264_videotoolbox", Label: "Apple VideoToolbox", Hardware: true},
		}
	case "linux":
		return []EncoderInfo{
			{Codec: "h264_nvenc", Label: "NVIDIA NVENC", Hardware: true},
			{Codec: "h264_qsv", Label: "Intel QuickSync", Hardware: true},
		}
	default:
		return nil
	}
}

func probeEncoder(parent context.Context, ffmpegPath, codec string) bool {
	ctx, cancel := context.WithTimeout(parent, 4*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, ffmpegPath,
		"-hide_banner", "-loglevel", "error",
		"-f", "lavfi", "-i", "color=c=black:s=256x256:d=0.1:r=30",
		"-frames:v", "1",
		"-pix_fmt", "yuv420p",
		"-c:v", codec,
		"-f", "null", "-",
	)
	hideWindow(cmd)
	return cmd.Run() == nil
}

// VideoEncoderArgs returns FFmpeg video encoding flags for the chosen encoder and profile ("final" | "segment").
func VideoEncoderArgs(enc EncoderInfo, profile string) []string {
	isSeg := profile == "segment"
	switch enc.Codec {
	case "h264_nvenc":
		if isSeg {
			return []string{"-c:v", "h264_nvenc", "-pix_fmt", "yuv420p", "-preset", "p2", "-rc", "vbr", "-cq", "16", "-b:v", "0"}
		}
		return []string{"-c:v", "h264_nvenc", "-pix_fmt", "yuv420p", "-preset", "p4", "-rc", "vbr", "-cq", "19", "-b:v", "0"}
	case "h264_qsv":
		if isSeg {
			return []string{"-c:v", "h264_qsv", "-pix_fmt", "yuv420p", "-preset", "veryfast", "-global_quality", "17"}
		}
		return []string{"-c:v", "h264_qsv", "-pix_fmt", "yuv420p", "-preset", "faster", "-global_quality", "20"}
	case "h264_amf":
		if isSeg {
			return []string{"-c:v", "h264_amf", "-pix_fmt", "yuv420p", "-quality", "speed", "-rc", "cqp", "-qp_i", "16", "-qp_p", "16"}
		}
		return []string{"-c:v", "h264_amf", "-pix_fmt", "yuv420p", "-quality", "balanced", "-rc", "cqp", "-qp_i", "19", "-qp_p", "19"}
	case "h264_videotoolbox":
		if isSeg {
			return []string{"-c:v", "h264_videotoolbox", "-pix_fmt", "yuv420p", "-q:v", "78"}
		}
		return []string{"-c:v", "h264_videotoolbox", "-pix_fmt", "yuv420p", "-q:v", "68"}
	default:
		if isSeg {
			return []string{"-c:v", "libx264", "-pix_fmt", "yuv420p", "-crf", "16", "-preset", "veryfast"}
		}
		return []string{"-c:v", "libx264", "-pix_fmt", "yuv420p", "-crf", "18", "-preset", "fast"}
	}
}
