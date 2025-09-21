package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	return p
}

func TestScanNpm_V2Lock(t *testing.T) {
	tdir := t.TempDir()
	lock := `{
	  "packages": {
	    "": {"name": "root", "version": "1.0.0"},
	    "node_modules/react": {"version": "18.2.0"},
	    "node_modules/@scope/pkg": {"version": "2.3.4", "name": "@scope/pkg"}
	  }
	}`
	writeFile(t, tdir, "package-lock.json", lock)

	pkgs, err := scanNpm(tdir)
	if err != nil {
		t.Fatalf("scanNpm error: %v", err)
	}
	got := map[string]string{}
	for _, p := range pkgs {
		got[p.Name] = p.Version
	}
	if got["react"] != "18.2.0" {
		t.Fatalf("want react 18.2.0, got %q", got["react"])
	}
	if got["@scope/pkg"] != "2.3.4" {
		t.Fatalf("want @scope/pkg 2.3.4, got %q", got["@scope/pkg"])
	}
}

func TestScanNpm_V1Lock(t *testing.T) {
	tdir := t.TempDir()
	lock := `{
	  "dependencies": {
	    "left-pad": {"version": "1.3.0"},
	    "chalk": {"version": "4.1.2"}
	  }
	}`
	writeFile(t, tdir, "package-lock.json", lock)

	pkgs, err := scanNpm(tdir)
	if err != nil {
		t.Fatalf("scanNpm error: %v", err)
	}
	got := map[string]string{}
	for _, p := range pkgs {
		got[p.Name] = p.Version
	}
	if got["left-pad"] != "1.3.0" || got["chalk"] != "4.1.2" {
		t.Fatalf("unexpected results: %#v", got)
	}
}

func makeFakeNpm(t *testing.T, dir string, content string) string {
	t.Helper()
	name := "npm"
	if runtime.GOOS == "windows" {
		name = "npm.cmd"
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatalf("write fake npm: %v", err)
	}
	return path
}

func TestRunNpmAuditSignatures_NotFound(t *testing.T) {
	tdir := t.TempDir()
	old := os.Getenv("PATH")
	defer os.Setenv("PATH", old)
	os.Setenv("PATH", tdir) // empty path without npm

	res := runNpmAuditSignatures(tdir)
	if !res.NpmNotFound {
		t.Fatalf("expected NpmNotFound=true, got %#v", res)
	}
}

func TestRunNpmAuditSignatures_NoProjectFiles(t *testing.T) {
	tdir := t.TempDir()
	// Ensure npm exists on PATH by making a fake that should not be called
	bin := t.TempDir()
	makeFakeNpm(t, bin, "#!/bin/sh\necho should-not-run\nexit 2\n")
	old := os.Getenv("PATH")
	defer os.Setenv("PATH", old)
	os.Setenv("PATH", bin+string(os.PathListSeparator)+old)

	res := runNpmAuditSignatures(tdir)
	if res.Ran {
		t.Fatalf("expected Ran=false when no package files, got %#v", res)
	}
	if !strings.Contains(res.Summary, "no package-lock.json") {
		t.Fatalf("unexpected summary: %q", res.Summary)
	}
}

func TestRunNpmAuditSignatures_Success(t *testing.T) {
	tdir := t.TempDir()
	writeFile(t, tdir, "package.json", "{\n  \"name\": \"x\", \"version\": \"1.0.0\"\n}")
	bin := t.TempDir()
	makeFakeNpm(t, bin, "#!/bin/sh\necho all good\nexit 0\n")
	old := os.Getenv("PATH")
	defer os.Setenv("PATH", old)
	os.Setenv("PATH", bin+string(os.PathListSeparator)+old)

	res := runNpmAuditSignatures(tdir)
	if !res.Ran || !res.Ok || !strings.Contains(res.RawOutput, "all good") {
		t.Fatalf("unexpected result: %#v", res)
	}
	if res.Summary == "" {
		t.Fatalf("expected summary to be set")
	}
}

func TestRunNpmAuditSignatures_Failure(t *testing.T) {
	tdir := t.TempDir()
	writeFile(t, tdir, "package.json", "{\n  \"name\": \"x\", \"version\": \"1.0.0\"\n}")
	bin := t.TempDir()
	makeFakeNpm(t, bin, "#!/bin/sh\necho signatures missing\nexit 1\n")
	old := os.Getenv("PATH")
	defer os.Setenv("PATH", old)
	os.Setenv("PATH", bin+string(os.PathListSeparator)+old)

	res := runNpmAuditSignatures(tdir)
	if !res.Ran || res.Ok {
		t.Fatalf("expected failure result, got %#v", res)
	}
	if !strings.Contains(res.Summary, "signatures missing") {
		t.Fatalf("expected summary to include message, got %q", res.Summary)
	}
}
