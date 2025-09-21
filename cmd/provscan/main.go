package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	// quick fail if no command is provided
	if len(os.Args) < 2 {
		usage()
		return
	}
	switch os.Args[1] {
	case "scan":
		cmdScan(os.Args[2:])
	case "verify":
		cmdVerify(os.Args[2:])
	case "-h", "--help", "help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Println(`provscan — simple supply chain lister & provenance verifier

Usage:
  provscan scan dir <path> [--json]
  provscan verify image <image-ref> [--json]
  provscan verify dockerfile <path> [--json]

Examples:
  provscan scan dir . --json
  provscan verify image ghcr.io/acme/app:1.2.3
  provscan verify dockerfile ./Dockerfile`)
}

func cmdScan(args []string) {
	fs := flag.NewFlagSet("scan", flag.ExitOnError)
	jsonOut := fs.Bool("json", false, "JSON output")
	rest, err := parseWithInterspersed(fs, args)
	if err != nil {
		fail(err)
	}
	if len(rest) < 1 || rest[0] != "dir" || len(rest) < 2 {
		fmt.Fprintln(os.Stderr, "usage: provscan scan dir <path> [--json]")
		os.Exit(2)
	}
	dir := rest[1]

	var out Output
	out.Kind = "scan"

	goMods, _ := scanGo(dir)
	npmPkgs, _ := scanNpm(dir)

	// Run npm audit signatures if lockfile exists
	npmAudit := runNpmAuditSignatures(dir)

	// Discover Dockerfiles and verify base image provenance
	var imageVerifications []ImageVerification
	if dockerfiles, err := discoverDockerfiles(dir); err == nil {
		seenImages := map[string]bool{}
		for _, df := range dockerfiles {
			imgs, err := parseDockerfileBaseImages(df)
			if err != nil {
				continue
			}
			for _, img := range imgs {
				if seenImages[img] {
					continue
				}
				seenImages[img] = true
				imageVerifications = append(imageVerifications, verifyImage(img))
			}
		}
	}

	result := map[string]interface{}{
		"goModules":          goMods,
		"npmPackages":        npmPkgs,
		"npmAuditSignatures": npmAudit,
		"imageVerifications": imageVerifications,
	}
	out.Items = result

	if *jsonOut {
		writeJSON(out)
		return
	}
	// Pretty print
	fmt.Println("# Go modules")
	for _, m := range goMods {
		ind := ""
		if m.Indirect {
			ind = " (indirect)"
		}
		fmt.Printf("- %s@%s%s\n", m.Path, m.Version, ind)
	}
	fmt.Println("\n# npm packages")
	for _, p := range npmPkgs {
		fmt.Printf("- %s@%s\n", p.Name, p.Version)
	}
	// Print npm audit signatures result (summary only)
	if npmAudit.Ran || npmAudit.NpmNotFound || npmAudit.Summary != "" {
		fmt.Println("\n# npm audit signatures")
		status := "not run"
		if npmAudit.NpmNotFound {
			status = "npm not found"
		} else if npmAudit.Ran {
			if npmAudit.Ok {
				status = "ok"
			} else {
				status = "failed"
			}
		}
		fmt.Printf("- status: %s\n", status)
		if npmAudit.Summary != "" {
			fmt.Printf("  summary: %s\n", npmAudit.Summary)
		}
	}
	if len(imageVerifications) > 0 {
		fmt.Println("\n# Image provenance")
		for _, r := range imageVerifications {
			fmt.Printf("- %s\n", r.Image)
			fmt.Printf("  Signature:  %v\n", r.SignatureVerified)
			fmt.Printf("  Provenance: %v\n", r.ProvenanceVerified)
		}
	}
}

func cmdVerify(args []string) {
	fs := flag.NewFlagSet("verify", flag.ExitOnError)
	jsonOut := fs.Bool("json", false, "JSON output")
	rest, err := parseWithInterspersed(fs, args)
	if err != nil {
		fail(err)
	}
	if len(rest) < 2 {
		fmt.Fprintln(os.Stderr, "usage: provscan verify (image <ref> | dockerfile <path>) [--json]")
		os.Exit(2)
	}

	var results []ImageVerification

	switch rest[0] {
	case "image":
		img := rest[1]
		v := verifyImage(img)
		results = append(results, v)
	case "dockerfile":
		path := rest[1]
		images, err := parseDockerfileBaseImages(path)
		if err != nil {
			fail(err)
		}
		seen := map[string]bool{}
		for _, img := range images {
			if seen[img] {
				continue
			}
			seen[img] = true
			results = append(results, verifyImage(img))
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: provscan verify (image <ref> | dockerfile <path>) [--json]")
		os.Exit(2)
	}

	out := Output{Kind: "verify", Results: results}
	if *jsonOut {
		writeJSON(out)
		return
	}
	for _, r := range results {
		fmt.Printf("Image: %s\n", r.Image)
		fmt.Printf("  Signature:  %v\n", r.SignatureVerified)
		fmt.Printf("  Provenance: %v\n\n", r.ProvenanceVerified)
	}
}
