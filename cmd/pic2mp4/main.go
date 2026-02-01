package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"example/mp42pic/internal/cache"
	"example/mp42pic/internal/compose"
	"example/mp42pic/internal/fsutil"
	"example/mp42pic/internal/version"
)

func main() {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to get working directory:", err)
		os.Exit(1)
	}

	inRoot := filepath.Join(cwd, "pictures_input")
	outRoot := filepath.Join(cwd, "video_output")

	if _, err := os.Stat(inRoot); err != nil {
		fmt.Fprintf(os.Stderr, "input folder not found: %s\n", inRoot)
		fmt.Println("Please create 'pictures_input/<task>' and place images inside the task folder.")
		os.Exit(1)
	}
	if err := os.MkdirAll(outRoot, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "failed to create video_output directory:", err)
		os.Exit(1)
	}

	ffmpegPath, err := locateFFmpeg()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	cachePath := filepath.Join(cwd, "cache.json")
	db, err := cache.LoadDB(cachePath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to load cache:", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	entries, _ := os.ReadDir(inRoot)
	var produced int
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		task := e.Name()
		sub := filepath.Join(inRoot, task)
		frames, _ := readImages(sub)
		if len(frames) == 0 {
			continue
		}
		outDir := filepath.Join(outRoot, task)
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "failed to create %s: %v\n", outDir, err)
			continue
		}
		outPath := filepath.Join(outDir, task+".mp4")

		// Cache check per task based on images dir signature
		sig, sigErr := fsutil.DirSignature(sub, false)
		key := "pic2mp4|" + task
		if sigErr == nil {
			if c, ok := db.Get(key); ok {
				if c.Tool == "pic2mp4" && c.ToolVersion == version.Version && c.InputSig == sig {
					fmt.Printf("Unchanged, skip compose: %s -> %s\n", sub, outPath)
					produced++
					continue
				}
			}
		}

		fmt.Printf("Composing %s -> %s (frames: %d)\n", sub, outPath, len(frames))
		if err := compose.ComposeVideoFromFrames(ctx, frames, 8, outPath, ffmpegPath); err != nil {
			fmt.Fprintf(os.Stderr, "compose error for %s: %v\n", task, err)
			continue
		}
		if sig != "" {
			db.Set(key, cache.Entry{Tool: "pic2mp4", ToolVersion: version.Version, InputSig: sig})
			_ = db.Save(cachePath)
		}
		produced++
	}

	if produced == 0 {
		fmt.Println("No task folders with images found in pictures_input.")
		return
	}

	fmt.Printf("Done. Videos: %d. Output root: %s\n", produced, outRoot)
}

func readImages(dir string) ([]string, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		lower := strings.ToLower(name)
		if strings.HasSuffix(lower, ".png") || strings.HasSuffix(lower, ".jpg") || strings.HasSuffix(lower, ".jpeg") {
			paths = append(paths, filepath.Join(dir, name))
		}
	}
	sort.Strings(paths)
	return paths, nil
}

func locateFFmpeg() (string, error) {
	if p, err := exec.LookPath("ffmpeg"); err == nil {
		return p, nil
	}
	if env := os.Getenv("FFMPEG_PATH"); env != "" {
		if _, err := os.Stat(env); err == nil {
			if abs, err2 := filepath.Abs(env); err2 == nil {
				return abs, nil
			}
			return env, nil
		}
	}
	local := filepath.Join(".", "ffmpeg.exe")
	if _, err := os.Stat(local); err == nil {
		if abs, err2 := filepath.Abs(local); err2 == nil {
			return abs, nil
		}
		return local, nil
	}
	return "", fmt.Errorf("ffmpeg not found; add to PATH, set FFMPEG_PATH, or place ffmpeg.exe next to the program")
}
