package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"example/mp42pic/internal/cache"
	"example/mp42pic/internal/fsutil"
	"example/mp42pic/internal/renumber"
	"example/mp42pic/internal/version"
)

func main() {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to get working directory:", err)
		os.Exit(1)
	}

	inRoot := filepath.Join(cwd, "frames_input")
	if _, err := os.Stat(inRoot); err != nil {
		fmt.Fprintf(os.Stderr, "input folder not found: %s\n", inRoot)
		fmt.Println("Please create 'frames_input/<task>' and place frame images inside the task folder.")
		os.Exit(1)
	}

	outRoot := filepath.Join(cwd, "frames_output")
	if err := os.MkdirAll(outRoot, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "failed to create frames_output directory:", err)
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

	var foundAny bool
	var hadError bool
	for _, t := range tasks {
		if !t.IsDir() {
			continue
		}
		taskName := t.Name()
		taskIn := filepath.Join(inRoot, taskName)
		taskOut := filepath.Join(outRoot, taskName)

		// Cache check: key per task directory
		sig, sigErr := fsutil.DirSignature(taskIn, false)
		key := "renum|" + taskName
		if sigErr == nil {
			if c, ok := db.Get(key); ok {
				if c.Tool == "renum" && c.ToolVersion == version.Version && c.InputSig == sig {
					fmt.Printf("Unchanged, skip: %s\n", taskName)
					continue
				}
			}
		}

		start := time.Now()
		fmt.Printf("Renumbering frames: %s -> %s\n", taskIn, taskOut)
		if err := renumber.RenumberFrames(taskIn, taskOut); err != nil {
			hadError = true
			fmt.Fprintf(os.Stderr, "error renumbering %s: %v\n", taskName, err)
			continue
		}

		// Save cache
		if sig != "" {
			db.Set(key, cache.Entry{Tool: "renum", ToolVersion: version.Version, InputSig: sig})
			_ = db.Save(cachePath)
		}
		fmt.Printf("Done: %s in %s\n", taskName, time.Since(start).Truncate(time.Millisecond))
		foundAny = true
	}

	if !foundAny {
		fmt.Println("No task folders found in frames_input.")
		os.Exit(1)
	}
	if hadError {
		os.Exit(1)
	}

	fmt.Printf("All renumbering finished. Output root: %s\n", outRoot)
}
