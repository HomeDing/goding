// input_test.go - Tests for the Windows audio input element
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

package elements

import "testing"

func TestNewInputFactory(t *testing.T) {
	input := NewInputFactory("microphone").(*Input)

	if got, want := input.GetKey(), "input/microphone"; got != want {
		t.Fatalf("GetKey() = %q, want %q", got, want)
	}
	if got := input.Config["name"]; got != "" {
		t.Fatalf("name config = %q, want empty", got)
	}
	if got := input.Config["osd"]; got != "1" {
		t.Fatalf("osd = %q, want 1", got)
	}
	if got := input.Values["volume"]; got != "50" {
		t.Fatalf("volume = %q, want 50", got)
	}
	if _, exists := input.Values["value"]; exists {
		t.Fatal("value should not be stored as an Input runtime value")
	}
	if got := input.Values["mute"]; got != "0" {
		t.Fatalf("mute = %q, want 0", got)
	}
	if input.Loop() {
		t.Fatal("Loop() = true, want false")
	}
}

func TestInputSetNormalizesBooleans(t *testing.T) {
	input := NewInputFactory("microphone").(*Input)

	if !input.Set("name", "USB Microphone") {
		t.Fatal("expected name config to be accepted")
	}
	if got := input.Config["name"]; got != "usb microphone" {
		t.Fatalf("name = %q, want usb microphone", got)
	}
	if input.Set("socks", "on") {
		t.Fatal("expected unknown socks key to be rejected")
	}

	if !input.Set("mute", "YES") {
		t.Fatal("expected yes to be accepted")
	}
	if got := input.Values["mute"]; got != "1" {
		t.Fatalf("mute = %q, want 1", got)
	}

	if !input.Set("mute", "off") {
		t.Fatal("expected off to be accepted")
	}
	if got := input.Values["mute"]; got != "0" {
		t.Fatalf("mute = %q, want 0", got)
	}

	if !input.Set("mute", "sometimes") {
		t.Fatal("expected an unsupported boolean value for a known key to be accepted")
	}
	if got := input.Values["mute"]; got != "0" {
		t.Fatalf("invalid boolean input should be stored as 0, got %q", got)
	}
}

func TestInputSetDeviceNameAlias(t *testing.T) {
	input := NewInputFactory("microphone").(*Input)

	if !input.Set("device", "USB Microphone") {
		t.Fatal("expected legacy device alias to be accepted")
	}
	if got := input.Config["name"]; got != "usb microphone" {
		t.Fatalf("name = %q, want usb microphone", got)
	}
	if _, exists := input.Config["device"]; exists {
		t.Fatal("device should not be stored as an Input configuration key")
	}
}

func TestInputTracksConfiguredStartupState(t *testing.T) {
	input := NewInputFactory("microphone").(*Input)
	if input.volumeConfigured || input.muteConfigured {
		t.Fatal("new Input should not treat defaults as configured startup values")
	}
	if !input.Set("volume", "74") {
		t.Fatal("expected volume to be accepted")
	}
	if !input.Set("mute", "1") {
		t.Fatal("expected mute to be accepted")
	}
	if !input.volumeConfigured || !input.muteConfigured {
		t.Fatal("explicit volume/mute settings should be tracked")
	}
}

func TestInputSetVolume(t *testing.T) {
	input := NewInputFactory("microphone").(*Input)

	if !input.Set("volume", "25") {
		t.Fatal("expected volume runtime value to be accepted")
	}
	if got := input.Values["volume"]; got != "25" {
		t.Fatalf("volume = %q, want 25", got)
	}

	if !input.Set("volume", "125") {
		t.Fatal("expected over-range volume to be accepted and clamped")
	}
	if got := input.Values["volume"]; got != "100" {
		t.Fatalf("volume = %q, want 100", got)
	}

	if !input.Set("volume", "-5") {
		t.Fatal("expected negative volume to be accepted and clamped")
	}
	if got := input.Values["volume"]; got != "0" {
		t.Fatalf("volume = %q, want 0", got)
	}

	if input.Set("volume", "not-a-number") {
		t.Fatal("expected invalid numeric volume to be rejected")
	}
	if got := input.Values["volume"]; got != "0" {
		t.Fatalf("invalid volume changed state: got %q, want 0", got)
	}
}

func TestInputSetValueAlias(t *testing.T) {
	input := NewInputFactory("microphone").(*Input)

	if !input.Set("value", "74") {
		t.Fatal("expected value alias to be accepted")
	}
	if _, exists := input.Values["value"]; exists {
		t.Fatal("value should not be stored as an Input runtime value")
	}
	if got := input.Values["volume"]; got != "74" {
		t.Fatalf("volume = %q, want 74", got)
	}

	if !input.Set("volume", "63") {
		t.Fatal("expected volume to be accepted")
	}
	if got := input.Values["volume"]; got != "63" {
		t.Fatalf("volume = %q, want 63", got)
	}
}

func TestParseVolumeClampsSharedValues(t *testing.T) {
	tests := []struct {
		value string
		want  int
		ok    bool
	}{
		{value: "-5", want: 0, ok: true},
		{value: "25", want: 25, ok: true},
		{value: "125", want: 100, ok: true},
		{value: "invalid", want: 0, ok: false},
	}

	for _, test := range tests {
		got, ok := parseVolume(test.value)
		if got != test.want || ok != test.ok {
			t.Errorf("parseVolume(%q) = (%d, %v), want (%d, %v)", test.value, got, ok, test.want, test.ok)
		}
	}
}

// End.
