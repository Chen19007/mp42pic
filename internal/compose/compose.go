package compose

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

// ComposeVideoFromFrames creates an MP4 from the given PNG frames at the specified fps.
// It copies the selected frames into a temp directory with sequential names and then uses ffmpeg.
func ComposeVideoFromFrames(ctx context.Context, frames []string, fps int, outputPath string, ffmpegPath string) error {
	if len(frames) == 0 {
		return errors.New("no frames provided")
	}
	if fps <= 0 {
		fps = 8
	}

	tmpDir, err := os.MkdirTemp("", "compose_frames_*")
	if err != nil {
		return fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	for i, src := range frames {
		dst := filepath.Join(tmpDir, fmt.Sprintf("sel_%03d.png", i+1))
		if err := copyFile(src, dst); err != nil {
			return fmt.Errorf("copy frame %s: %w", src, err)
		}
	}

	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return fmt.Errorf("ensure output dir: %w", err)
	}

	pattern := filepath.Join(tmpDir, "sel_%03d.png")
	args := []string{
		"-y", // overwrite output without asking
		"-framerate", fmt.Sprintf("%d", fps),
		"-i", pattern,
		"-vf", "format=yuv420p",
		"-movflags", "+faststart",
		outputPath,
	}

	cmd := exec.CommandContext(ctx, ffmpegPath, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ffmpeg compose failed: %w", err)
	}
	return nil
}

func copyFile(src, dst string) error {
	s, err := os.Open(src)
	if err != nil {
		return err
	}
	defer s.Close()
	d, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer d.Close()
	if _, err := io.Copy(d, s); err != nil {
		return err
	}
	return d.Close()
}
