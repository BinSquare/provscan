package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func scanNpm(dir string) ([]NpmPackage, error) {
	lockV2 := filepath.Join(dir, "package-lock.json")
	if _, err := os.Stat(lockV2); err != nil {
		// no npm lock
		return nil, err
	}
	data, err := os.ReadFile(lockV2)
	if err != nil {
		return nil, err
	}
	// Try v2 structure: {"packages": {"node_modules/pkg":{"version":"x"}}}
	var v2 struct {
		Packages map[string]struct {
			Version string `json:"version"`
			Name    string `json:"name"`
		} `json:"packages"`
	}
	if err := json.Unmarshal(data, &v2); err == nil && len(v2.Packages) > 0 {
		res := []NpmPackage{}
		for path, meta := range v2.Packages {
			if path == "" || path == "." {
				continue
			}
			name := meta.Name
			if name == "" {
				// derive from path "node_modules/<name>"
				segs := strings.Split(path, "node_modules/")
				if len(segs) == 2 {
					name = segs[1]
				} else {
					name = path
				}
			}
			if meta.Version == "" {
				continue
			}
			res = append(res, NpmPackage{Name: name, Version: meta.Version})
		}
		return res, nil
	}
	var v1 struct {
		Dependencies map[string]struct {
			Version      string                 `json:"version"`
			Dependencies map[string]interface{} `json:"dependencies"`
			Requires     map[string]interface{} `json:"requires"`
		} `json:"dependencies"`
	}
	if err := json.Unmarshal(data, &v1); err != nil {
		return nil, err
	}
	var res []NpmPackage
	for name, meta := range v1.Dependencies {
		res = append(res, NpmPackage{Name: name, Version: meta.Version})
	}
	return res, nil
}

// runNpmAuditSignatures executes `npm audit signatures` in the given directory.
// It captures success/failure and output without failing the overall scan.
func runNpmAuditSignatures(dir string) NpmAuditSignaturesResult {
	res := NpmAuditSignaturesResult{WorkingDirectory: dir}
	if !hasBinary("npm") {
		res.NpmNotFound = true
		res.Summary = "npm not found on PATH"
		return res
	}
	// Only run if there is a lockfile or package.json present
	if _, err := os.Stat(filepath.Join(dir, "package-lock.json")); err != nil {
		if _, err2 := os.Stat(filepath.Join(dir, "package.json")); err2 != nil {
			res.Summary = "no package-lock.json or package.json found"
			return res
		}
	}
	cmd := exec.Command("npm", "audit", "signatures")
	cmd.Dir = dir
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	res.Ran = true
	res.RawOutput = trim(buf.String(), 64<<10)
	if err != nil {
		// npm exits non-zero when signatures are missing/invalid
		res.Ok = false
		res.Error = err.Error()
		// Try to derive a short summary line
		sc := bufio.NewScanner(bytes.NewReader(buf.Bytes()))
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line != "" {
				res.Summary = line
				break
			}
		}
		return res
	}
	res.Ok = true
	// best-effort summary
	res.Summary = "all signatures verified"
	return res
}
