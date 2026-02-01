package renumber

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type frameFile struct {
	path     string
	number   int
	filename string
}

type byFrameNumber []frameFile

func (f byFrameNumber) Len() int           { return len(f) }
func (f byFrameNumber) Less(i, j int) bool { return f[i].number < f[j].number }
func (f byFrameNumber) Swap(i, j int)      { f[i], f[j] = f[j], f[i] }

// extractFrameNumber extracts the numeric suffix from a frame filename.
// Supports formats: "frame_000003.png" -> 3, "frame_5.png" -> 5
func extractFrameNumber(filename string) (int, bool) {
	// Remove extension
	base := strings.TrimSuffix(filename, filepath.Ext(filename))

	// Find last underscore
	lastUnderscore := strings.LastIndex(base, "_")
	if lastUnderscore == -1 || lastUnderscore == len(base)-1 {
		return 0, false
	}

	// Extract digits after last underscore
	numStr := base[lastUnderscore+1:]
	if numStr == "" {
		return 0, false
	}

	// Verify all characters are digits
	for _, ch := range numStr {
		if ch < '0' || ch > '9' {
			return 0, false
		}
	}

	// Parse as integer
	num, err := strconv.Atoi(numStr)
	if err != nil {
		return 0, false
	}

	return num, true
}

// readFrameFiles reads all PNG files from dir and extracts their frame numbers.
func readFrameFiles(dir string) ([]frameFile, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read directory: %w", err)
	}

	var frames []frameFile
	var skipped []string

	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		lower := strings.ToLower(name)
		if !strings.HasSuffix(lower, ".png") {
			continue
		}

		num, ok := extractFrameNumber(name)
		if !ok {
			skipped = append(skipped, name)
			continue
		}

		frames = append(frames, frameFile{
			path:     filepath.Join(dir, name),
			number:   num,
			filename: name,
		})
	}

	if len(skipped) > 0 {
		// Log warning but don't fail
		for _, s := range skipped {
			fmt.Printf("Warning: skipped file (no frame number): %s\n", s)
		}
	}

	if len(frames) == 0 {
		return nil, fmt.Errorf("no valid frame files found in %s", dir)
	}

	return frames, nil
}

// RenumberFrames copies frames from inputDir to outputDir with sequential numbering.
func RenumberFrames(inputDir string, outputDir string) error {
	if inputDir == "" {
		return fmt.Errorf("inputDir must not be empty")
	}
	if outputDir == "" {
		return fmt.Errorf("outputDir must not be empty")
	}

	// Read and sort frames by extracted number
	frames, err := readFrameFiles(inputDir)
	if err != nil {
		return err
	}
	sort.Sort(byFrameNumber(frames))

	// Clean output directory
	if _, statErr := os.Stat(outputDir); statErr == nil {
		if remErr := os.RemoveAll(outputDir); remErr != nil {
			return fmt.Errorf("clean output dir: %w", remErr)
		}
	}
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return fmt.Errorf("create output dir: %w", err)
	}

	// Copy frames with new sequential numbers
	fmt.Printf("Processing %d frames...\n", len(frames))
	for i, frame := range frames {
		newNum := i + 1
		newName := fmt.Sprintf("frame_%06d.png", newNum)
		dstPath := filepath.Join(outputDir, newName)

		if err := copyFile(frame.path, dstPath); err != nil {
			return fmt.Errorf("copy %s: %w", frame.filename, err)
		}
	}

	return nil
}

// copyFile copies a file from src to dst.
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
