package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeGoMod(t *testing.T, dir, content string) string {
	p := filepath.Join(dir, "go.mod")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	return p
}

func TestScanGo_NoGoMod(t *testing.T) {
	tdir := t.TempDir()
	if _, err := scanGo(tdir); err == nil {
		t.Fatalf("expected error when no go.mod present")
	}
}

func TestScanGo_MinimalModule(t *testing.T) {
	tdir := t.TempDir()
	writeGoMod(t, tdir, "module example.com/min\n\ngo 1.22\n")
	mods, err := scanGo(tdir)
	if err != nil {
		t.Fatalf("scanGo error: %v", err)
	}
	// Should at least include the main module with no version
	var found bool
	for _, m := range mods {
		if m.Path == "example.com/min" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected to find main module in list: %#v", mods)
	}
}

func TestScanGo_WithLocalReplace(t *testing.T) {
	tdir := t.TempDir()
	// Create a dummy local module to be replaced
	local := filepath.Join(tdir, "localdep")
	if err := os.MkdirAll(local, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	writeGoMod(t, local, "module example.com/localdep\n\ngo 1.22\n")
	// Parent module with replace to local module
	mod := strings.Join([]string{
		"module example.com/app",
		"",
		"go 1.22",
		"",
		"require example.com/localdep v0.0.0",
		"replace example.com/localdep => ./localdep",
	}, "\n") + "\n"
	writeGoMod(t, tdir, mod)

	mods, err := scanGo(tdir)
	if err != nil {
		t.Fatalf("scanGo error: %v", err)
	}
	var haveApp, haveLocal bool
	for _, m := range mods {
		if m.Path == "example.com/app" {
			haveApp = true
		}
		if m.Path == "example.com/localdep" {
			haveLocal = true
		}
	}
	if !haveApp || !haveLocal {
		t.Fatalf("expected both modules listed, got: %#v", mods)
	}
}
