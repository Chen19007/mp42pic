package extract

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// locateFFmpeg tries PATH, FFMPEG_PATH env, and local ./ffmpeg.exe (Windows).
func locateFFmpeg() (string, error) {
	if p, err := exec.LookPath("ffmpeg"); err == nil {
		return p, nil
	}
	if env := os.Getenv("FFMPEG_PATH"); env != "" {
		if _, err := os.Stat(env); err == nil {
			abs, err2 := filepath.Abs(env)
			if err2 == nil {
				return abs, nil
			}
			return env, nil
		}
	}
	// Local directory fallback
	local := filepath.Join(".", "ffmpeg.exe")
	if _, err := os.Stat(local); err == nil {
		abs, err2 := filepath.Abs(local)
		if err2 == nil {
			return abs, nil
		}
		return local, nil
	}
	return "", errors.New("ffmpeg not found; add to PATH, set FFMPEG_PATH, or place ffmpeg.exe next to the program")
}

// ExtractFrames exports every decoded frame from the input video to PNG files in outputDir.
// Frames are exported at the source timing (no fps resampling), using sequential numbering.
func ExtractFrames(ctx context.Context, inputPath string, outputDir string) error {
	if inputPath == "" {
		return errors.New("inputPath must not be empty")
	}

	ffmpegPath, err := locateFFmpeg()
	if err != nil {
		return err
	}

	absInput, err := filepath.Abs(inputPath)
	if err != nil {
		return fmt.Errorf("resolve input path: %w", err)
	}

	// Clean output directory each run
	if _, statErr := os.Stat(outputDir); statErr == nil {
		if remErr := os.RemoveAll(outputDir); remErr != nil {
			return fmt.Errorf("clean output dir: %w", remErr)
		}
	}
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return fmt.Errorf("create output dir: %w", err)
	}

	pattern := filepath.Join(outputDir, "frame_%06d.png")

	var args []string
	// Input
	args = append(args, "-i", absInput)
	// Export every decoded frame without resampling
	args = append(args, "-fps_mode", "passthrough")
	// PNG output pattern
	args = append(args, pattern)

	cmd := exec.CommandContext(ctx, ffmpegPath, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ffmpeg failed: %w", err)
	}
	return nil
}
