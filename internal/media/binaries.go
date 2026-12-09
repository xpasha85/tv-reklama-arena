package media

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// Binaries holds resolved paths to ffmpeg and ffprobe executables.
type Binaries struct {
	FFmpeg  string
	FFprobe string
}

// Resolve locates ffmpeg and ffprobe in <exeDir>/bin, <cwd>/bin, or PATH.
func Resolve() (Binaries, error) {
	ffmpeg, err := resolveOne("ffmpeg")
	if err != nil {
		return Binaries{}, err
	}
	ffprobe, err := resolveOne("ffprobe")
	if err != nil {
		return Binaries{}, err
	}
	return Binaries{FFmpeg: ffmpeg, FFprobe: ffprobe}, nil
}

func resolveOne(name string) (string, error) {
	binName := name
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}

	var candidates []string
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), "bin", binName))
	}
	if cwd, err := os.Getwd(); err == nil {
		candidates = append(candidates, filepath.Join(cwd, "bin", binName))
	}

	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c, nil
		}
	}

	if p, err := exec.LookPath(name); err == nil {
		return p, nil
	}
	return "", fmt.Errorf("не найден %s (поместите в bin/%s или в PATH)", binName, binName)
}
