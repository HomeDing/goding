//go:build windows

// window_test.go - Tests for the Window element implementation
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

package elements

import "testing"

func TestWindowNameMatchesTitleAndApplication(t *testing.T) {
	window := NewWindowFactory("editor").(*Window)
	tests := []struct {
		name            string
		title           string
		applicationName string
		want            bool
	}{
		{name: "Edge", title: "Daily - Microsoft Edge", applicationName: "msedge.exe", want: true},
		{name: "CODE", title: "window.go - GoDing - Visual Studio Code", applicationName: "Code.exe", want: true},
		{name: "excel", title: "Budget - Excel", applicationName: "EXCEL.EXE", want: true},
		{name: "  edge  ", title: "Settings", applicationName: "msedge.exe", want: true},
		{name: "", title: "Notepad", applicationName: "notepad.exe", want: false},
		{name: "calendar", title: "Mail", applicationName: "outlook.exe", want: false},
	}

	for _, test := range tests {
		window.Set("name", test.name)
		if got := window.nameMatches(test.title, test.applicationName); got != test.want {
			t.Errorf("windowNameMatches(%q, %q, %q) = %v, want %v", test.name, test.title, test.applicationName, got, test.want)
		}
	}
}

func TestNewWindowFactory(t *testing.T) {
	window := NewWindowFactory("editor").(*Window)
	if window.GetKey() != "window/editor" {
		t.Fatalf("GetKey() = %q, want %q", window.GetKey(), "window/editor")
	}
	if window.Config["name"] != "" {
		t.Fatalf("name = %q, want empty", window.Config["name"])
	}
	if window.Config["osd"] != "1" {
		t.Fatalf("osd = %q, want 1", window.Config["osd"])
	}
	if window.Values["volume"] != "50" {
		t.Fatalf("volume = %q, want 50", window.Values["volume"])
	}
	if window.Values["mute"] != "0" {
		t.Fatalf("mute = %q, want 0", window.Values["mute"])
	}
}

func TestWindowSetForegroundUsesConfiguredName(t *testing.T) {
	window := NewWindowFactory("browser").(*Window)
	if !window.Set("name", "Edge") {
		t.Fatal("expected name configuration to be recognized")
	}

	if !window.Set("foreground", "1") {
		t.Fatal("expected foreground action to be recognized")
	}
}

func TestWindowSetForegroundWithEmptyName(t *testing.T) {
	window := NewWindowFactory("missing").(*Window)
	if !window.Set("foreground", "1") {
		t.Fatal("expected foreground action to be recognized")
	}
}

func TestWindowSetMinimizeUsesConfiguredName(t *testing.T) {
	window := NewWindowFactory("browser").(*Window)
	if !window.Set("name", "Edge") {
		t.Fatal("expected name configuration to be recognized")
	}

	if !window.Set("minimize", "1") {
		t.Fatal("expected minimize action to be recognized")
	}
}

func TestWindowSetMinimizeWithEmptyName(t *testing.T) {
	window := NewWindowFactory("missing").(*Window)
	if !window.Set("minimize", "1") {
		t.Fatal("expected minimize action to be recognized")
	}
}

func TestFindWindowRejectsEmptyName(t *testing.T) {
	window := NewWindowFactory("missing").(*Window)
	if !window.Set("name", "  ") {
		t.Fatal("expected name configuration to be recognized")
	}
	hwnd, err := window.findWindow()
	if err == nil {
		t.Fatal("expected empty window name to return an error")
	}
	if hwnd != 0 {
		t.Fatalf("hwnd = %v, want zero", hwnd)
	}
}

func TestWindowTracksConfiguredStartupState(t *testing.T) {
	window := NewWindowFactory("edge").(*Window)
	if window.volumeConfigured || window.muteConfigured {
		t.Fatal("new Window should not treat defaults as configured startup values")
	}
	if !window.Set("volume", "74") {
		t.Fatal("expected volume to be accepted")
	}
	if !window.Set("mute", "1") {
		t.Fatal("expected mute to be accepted")
	}
	if !window.volumeConfigured || !window.muteConfigured {
		t.Fatal("explicit volume/mute settings should be tracked")
	}
}

func TestWindowSetValueAlias(t *testing.T) {
	window := NewWindowFactory("edge").(*Window)

	if !window.Set("value", "35") {
		t.Fatal("expected value alias to be accepted")
	}
	if got := window.Values["volume"]; got != "35" {
		t.Fatalf("volume = %q, want 35", got)
	}
	if _, exists := window.Values["value"]; exists {
		t.Fatal("value should not be stored as a Window runtime value")
	}
}

func TestWindowSetNormalizesName(t *testing.T) {
	window := NewWindowFactory("edge").(*Window)
	if !window.Set("name", "  Microsoft Edge  ") {
		t.Fatal("expected name to be accepted")
	}
	if got := window.Config["name"]; got != "microsoft edge" {
		t.Fatalf("name = %q, want microsoft edge", got)
	}
}

func TestWindowSetVolumeUsesConfiguredName(t *testing.T) {
	window := NewWindowFactory("browser").(*Window)
	if !window.Set("name", "Edge") {
		t.Fatal("expected name configuration to be recognized")
	}

	if !window.Set("volume", "125") {
		t.Fatal("expected volume action to be recognized")
	}
	if window.Values["volume"] != "100" {
		t.Fatalf("volume runtime value = %q, want 100", window.Values["volume"])
	}
}

func TestWindowSetMuteUsesConfiguredName(t *testing.T) {
	window := NewWindowFactory("browser").(*Window)
	if !window.Set("name", "Edge") {
		t.Fatal("expected name configuration to be recognized")
	}

	if !window.Set("mute", "true") {
		t.Fatal("expected mute action to be recognized")
	}
	if window.Values["mute"] != "1" {
		t.Fatalf("mute runtime value = %q, want 1", window.Values["mute"])
	}
}

// End.
