.PHONY: build run
build:
	go build -o bin/provscan ./cmd/provscan
run:
	go run ./cmd/provscan --help
