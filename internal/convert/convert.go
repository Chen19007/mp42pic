package convert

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
		if _, err := os.Sktat(env); err == nil {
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

// ConvertToOGV converts an MP4 video to OGV format.
func ConvertToOGV(ctx context.Context, inputPath string, outputPath string) error {
	if inputPath == "" {
		return errors.New("inputPath must not be empty")
	}
	if outputPath == "" {
		return errors.New("outputPath must not be empty")
	}

	ffmpegPath, err := locateFFmpeg()
	if err != nil {
		return err
	}

	absInput, err := filepath.Abs(inputPath)
	if err != nil {
		return fmt.Errorf("resolve input path: %w", err)
	}

	absOutput, err := filepath.Abs(outputPath)
	if err != nil {
		return fmt.Errorf("resolve output path: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(absOutput), 0o755); err != nil {
		return fmt.Errorf("create output dir: %w", err)
	}

	var args []string
	// Overwrite output
	args = append(args, "-y")
	// Input
	args = append(args, "-i", absInput)
	// Codec settings for OGV (Theora video, Vorbis audio)
	args = append(args, "-c:v", "libtheora", "-q:v", "7")
	args = append(args, "-c:a", "libvorbis", "-q:a", "5")
	// Output
	args = append(args, absOutput)

	cmd := exec.CommandContext(ctx, ffmpegPath, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ffmpeg failed: %w", err)
	}
	return nil
}

