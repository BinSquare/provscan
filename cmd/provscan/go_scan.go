package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

func scanGo(dir string) ([]GoModule, error) {
	goModPath := filepath.Join(dir, "go.mod")
	if _, err := os.Stat(goModPath); err != nil {
		return nil, err
	}
	cmd := exec.Command("go", "list", "-m", "-json", "all")
	cmd.Dir = dir
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	if err := cmd.Run(); err != nil {
		// Return best-effort (empty) with warning printed
		fmt.Fprintf(os.Stderr, "warning: go list failed: %v\n%s\n", err, buf.String())
		return nil, err
	}
	dec := json.NewDecoder(&buf)
	var mods []GoModule
	for {
		var obj struct {
			Path     string
			Version  string
			Indirect bool
		}
		if err := dec.Decode(&obj); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return mods, err
		}
		if obj.Path == "" {
			continue
		}
		mods = append(mods, GoModule{Path: obj.Path, Version: obj.Version, Indirect: obj.Indirect})
	}
	return mods, nil
}
