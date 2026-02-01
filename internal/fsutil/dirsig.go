package fsutil

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// DirSignature returns a stable signature string for all files under dir (non-recursive if recursive is false),
// based on file names, sizes, and modification times. It ignores subdirectories when recursive is false.
func DirSignature(dir string, recursive bool) (string, error) {
	h := sha256.New()
	write := func(name string, size int64, mod int64) {
		fmt.Fprintf(h, "%s|%d|%d\n", name, size, mod)
	}
	var entries []fs.DirEntry
	ents, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	entries = ents
	var files []string
	for _, e := range entries {
		if e.IsDir() {
			if recursive {
				sub := filepath.Join(dir, e.Name())
				sig, err := DirSignature(sub, true)
				if err != nil {
					return "", err
				}
				fmt.Fprintf(h, "DIR:%s:%s\n", e.Name(), sig)
			}
			continue
		}
		files = append(files, e.Name())
	}
	sort.Strings(files)
	for _, name := range files {
		fi, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			return "", err
		}
		write(name, fi.Size(), fi.ModTime().UnixNano())
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// FileSignature returns a signature for a single file based on size and modtime.
func FileSignature(path string) (string, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	fmt.Fprintf(h, "%s|%d|%d", filepath.Base(path), fi.Size(), fi.ModTime().UnixNano())
	return hex.EncodeToString(h.Sum(nil)), nil
}


