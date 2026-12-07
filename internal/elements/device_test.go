// device_test.go - Unit tests for the Device log element
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

package elements

import (
	"io"
	"os"
	"testing"
)

func TestNewDeviceFactory(t *testing.T) {
	device := NewDeviceFactory("0").(*Device)

	if got, want := device.GetKey(), "device/0"; got != want {
		t.Fatalf("GetKey() = %q, want %q", got, want)
	}
}

func TestDeviceSet(t *testing.T) {
	device := NewDeviceFactory("console").(*Device)

	oldStdout := os.Stdout
	readPipe, writePipe, err := os.Pipe()
	if err != nil {
		t.Fatalf("create stdout pipe: %v", err)
	}
	os.Stdout = writePipe

	if !device.Set("log", "level:high") {
		t.Fatal("expected log action to be accepted")
	}
	if !device.Set("log", "anything") {
		t.Fatal("expected second log action to be accepted")
	}

	writePipe.Close()
	os.Stdout = oldStdout
	output, err := io.ReadAll(readPipe)
	readPipe.Close()
	if err != nil {
		t.Fatalf("read stdout: %v", err)
	}
	if got, want := string(output), "level:high\nanything\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
	if _, exists := device.Config["log"]; exists {
		t.Fatal("log action must not be persisted in Config")
	}
	if _, exists := device.Values["log"]; exists {
		t.Fatal("log action must not be persisted in Values")
	}
	if device.Set("unknown", "value") {
		t.Fatal("expected unknown key to be rejected")
	}
}

func TestDeviceFactory(t *testing.T) {
	element, err := NewElement("DEVICE", "factory")
	if err != nil {
		t.Fatalf("NewElement() returned error: %v", err)
	}
	if got, want := element.GetKey(), "device/factory"; got != want {
		t.Fatalf("GetKey() = %q, want %q", got, want)
	}
}
