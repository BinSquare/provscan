package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func hasBinary(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func runCmdCapture(name string, args ...string) (bool, string) {
	cmd := exec.Command(name, args...)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	ok := (err == nil)
	return ok, buf.String()
}

func writeJSON(v interface{}) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

// parseWithInterspersed reorders flags to the front so that standard flag parsing
// works even if users provide flags after positional args (e.g., "--json" at end).
func parseWithInterspersed(fs *flag.FlagSet, args []string) ([]string, error) {
	var flagArgs []string
	var positionalArgs []string
	for _, a := range args {
		if strings.HasPrefix(a, "-") {
			flagArgs = append(flagArgs, a)
		} else {
			positionalArgs = append(positionalArgs, a)
		}
	}
	reordered := append(flagArgs, positionalArgs...)
	if err := fs.Parse(reordered); err != nil {
		return nil, err
	}
	return fs.Args(), nil
}

// trim returns s unchanged if its length is <= max. Otherwise it truncates s
// to max bytes and appends a truncation marker.
func trim(s string, max int) string {
	if max <= 0 {
		return ""
	}
	if len(s) <= max {
		return s
	}
	const marker = "…(truncated)"
	if max <= len(marker) {
		return s[:max]
	}
	return s[:max-len(marker)] + marker
}
