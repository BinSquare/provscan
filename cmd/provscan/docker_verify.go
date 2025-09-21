package main

import (
	"bufio"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func verifyImage(image string) ImageVerification {
	v := ImageVerification{Image: image}
	if !hasBinary("cosign") {
		v.SignatureOutput = "cosign not found on PATH"
		v.ProvenanceOutput = "cosign not found on PATH"
		return v
	}
	// cosign verify
	sigOK, sigOut := runCmdCapture("cosign", "verify", image)
	v.SignatureVerified = sigOK
	v.SignatureOutput = trim(sigOut, 16<<10)

	// cosign verify-attestation --type slsaprovenance
	provOK, provOut := runCmdCapture("cosign", "verify-attestation", "--type", "slsaprovenance", image)
	v.ProvenanceVerified = provOK
	v.ProvenanceOutput = trim(provOut, 16<<10)

	return v
}

func parseDockerfileBaseImages(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var images []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(strings.ToUpper(line), "FROM ") {
			// FROM <image> [AS name]
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				images = append(images, parts[1])
			}
		}
	}
	return images, sc.Err()
}

// discoverDockerfiles walks dir and returns candidate Dockerfile paths.
// It matches files named exactly "Dockerfile" or with ".Dockerfile" suffix
// and also common variants like "Dockerfile.*".
func discoverDockerfiles(dir string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			// Skip node_modules and vendor for speed
			name := d.Name()
			if name == "node_modules" || name == "vendor" || name == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		name := d.Name()
		if name == "Dockerfile" || strings.HasPrefix(name, "Dockerfile.") || strings.HasSuffix(name, ".Dockerfile") {
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}
