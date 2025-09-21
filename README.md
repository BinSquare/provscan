# Provscan: supply chain & provenance toolkit.

This is a defensive toolkit for software supply chain verifications + container provenance.

## Dev Install

```bash
make build
```

Requirements:

- Go 1.22

Supports:

- Npm
- Go
- Dockerfiles


## Usage

```bash
provscan scan dir ./my-project
provscan scan dir . --json
```

Verify a single container image:

```bash
provscan verify image ghcr.io/acme/app:1.2.3 --json
```

Parse a Dockerfile and verify:

```bash
provscan verify dockerfile ./Dockerfile
```
