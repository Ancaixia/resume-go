# Makefile for resume-cli
#
# Common tasks:
#   make build      - compile the binary into ./bin/resume-cli (Windows 下为 ./bin/resume-cli.exe)
#   make test       - run all Go tests
#   make samples    - (re)generate the demo sample files into ./samples
#   make run        - build then print the built-in help
#   make fmt        - gofmt the source tree
#   make vet        - go vet
#   make clean      - remove build artifacts
#   make docker     - build a Docker image named resume-cli
#   make demo       - build, generate samples, and run all 3 commands in --mock mode

# 跨平台后缀：Windows 上 Go 不会自动给 -o 补 .exe，这里显式加上
ifeq ($(OS),Windows_NT)
EXE := .exe
else
EXE :=
endif

BINARY      := bin/resume-cli$(EXE)
PKG         := github.com/example/resume-cli
IMAGE       := resume-cli

.PHONY: build test samples run fmt vet clean docker demo

build:
	go build -o $(BINARY) .

test:
	go test ./...

samples:
	go run ./cmd/gen-samples -out ./samples

run: build
	./$(BINARY) --help

fmt:
	gofmt -w .

vet:
	go vet ./...

clean:
	rm -rf bin/

docker:
	docker build -t $(IMAGE) .

demo: build samples
	@echo "\n### parse ###" && ./$(BINARY) parse ./samples/resume.pdf
	@echo "\n### extract (mock) ###" && ./$(BINARY) extract ./samples/resume.pdf --mock
	@echo "\n### score (mock) ###" && ./$(BINARY) score ./samples/resume.pdf --jd ./samples/jd.txt --mock
