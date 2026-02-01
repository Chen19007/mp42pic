package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"example/mp42pic/internal/cache"
	"example/mp42pic/internal/extract"
	"example/mp42pic/internal/fsutil"
	"example/mp42pic/internal/version"
)

func main() {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to get working directory:", err)
		os.Exit(1)
	}

	inRoot := filepath.Join(cwd, "video_input")
	if _, err := os.Stat(inRoot); err != nil {
		fmt.Fprintf(os.Stderr, "input folder not found: %s\n", inRoot)
		fmt.Println("Please create 'video_input/<task>' and place .mp4 files inside the task folder.")
		os.Exit(1)
	}

	outRoot := filepath.Join(cwd, "pictures_output")
	if err := os.MkdirAll(outRoot, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "failed to create pictures_output directory:", err)
		os.Exit(1)
	}

	cachePath := filepath.Join(cwd, "cache.json")
	db, err := cache.LoadDB(cachePath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to load cache:", err)
		os.Exit(1)
	}

	// Enumerate task subdirectories
	tasks, err := os.ReadDir(inRoot)
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to read input directory:", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var foundAny bool
	var hadError bool
	for _, t := range tasks {
		if !t.IsDir() {
			continue
		}
		taskName := t.Name()
		taskIn := filepath.Join(inRoot, taskName)
		entries, err := os.ReadDir(taskIn)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to read %s: %v\n", taskIn, err)
			hadError = true
			continue
		}

		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			name := e.Name()
			lower := strings.ToLower(name)
			if !strings.HasSuffix(lower, ".mp4") {
				continue
			}
			foundAny = true
			inPath := filepath.Join(taskIn, name)
			base := filepath.Base(inPath)
			nameOnly := strings.TrimSuffix(base, filepath.Ext(base))
			outDir := filepath.Join(outRoot, taskName, nameOnly)

			// Cache check (root-level): key per video path
			sig, sigErr := fsutil.FileSignature(inPath)
			key := "mp42pic|" + taskName + "|" + base
			if sigErr == nil {
				if c, ok := db.Get(key); ok {
					if c.Tool == "mp42pic" && c.ToolVersion == version.Version && c.InputSig == sig {
						fmt.Printf("Unchanged, skip: %s/%s\n", taskName, base)
						continue
					}
				}
			}

			// Clean output dir before export
			if _, statErr := os.Stat(outDir); statErr == nil {
				_ = os.RemoveAll(outDir)
			}

			start := time.Now()
			fmt.Printf("Exporting frames: [%s] %s -> %s\n", taskName, base, outDir)
			if err := extract.ExtractFrames(ctx, inPath, outDir); err != nil {
				hadError = true
				fmt.Fprintf(os.Stderr, "error exporting %s/%s: %v\n", taskName, base, err)
				continue
			}
			// Save cache
			if sig != "" {
				db.Set(key, cache.Entry{Tool: "mp42pic", ToolVersion: version.Version, InputSig: sig})
				_ = db.Save(cachePath)
			}
			fmt.Printf("Done: %s/%s in %s\n", taskName, base, time.Since(start).Truncate(time.Millisecond))
		}
	}

	if !foundAny {
		fmt.Println("No .mp4 files found under any 'video_input/<task>' subfolder.")
		os.Exit(1)
	}
	if hadError {
		os.Exit(1)
	}

	fmt.Printf("All exports finished. Output root: %s\n", outRoot)
}
