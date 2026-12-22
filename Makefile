# Makefile for goding - build, test, run the server

$(info )
$(info ===== Make of GoDing =====)
$(info )

.DEFAULT_GOAL := build
BINARY := goDing.exe
PKG := . # main.go

.PHONY: all build test run clean help

all: build

build:
	$(info building $(BINARY)...)
	go build -v -o $(BINARY) $(PKG)

buildTray:
	$(info building $(BINARY)...)
	go build -ldflags="-H=windowsgui" -v -o $(BINARY) $(PKG)

copyAutostart: buildTray
	$(info copying to autostart folder...)
	copy $(BINARY) "C:\Users\Matthias\autostart"

test:
	$(info testing...)
	go test ./...

run:
	go run $(PKG)

runVerbose:
	go run $(PKG) midi --device LPD --verbose serve
	
clean:
	go clean 
	del $(BINARY)

help:
	$(info Usage: make [target])
	$(info )
	$(info Targets:)
	$(info   build         - build the binary with terminal (default))
	$(info   buildTray     - build the binary Tray only)
	$(info   copyAutostart - copy the Tray binary to the autostart folder)
	$(info   test          - run go tests)
	$(info   run           - run with `go run`)
	$(info   clean         - remove built binaries)
	$(info   help          - show this help)
	$(info )
