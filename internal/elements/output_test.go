// output_test.go - Tests for the default audio output element
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

package elements

import "testing"

func TestNewOutputFactory(t *testing.T) {
	output := NewOutputFactory("speaker").(*Output)

	if got, want := output.GetKey(), "output/speaker"; got != want {
		t.Fatalf("GetKey() = %q, want %q", got, want)
	}
	if got := output.Config["name"]; got != "" {
		t.Fatalf("name config = %q, want empty", got)
	}
	if got := output.Values["default"]; got != "0" {
		t.Fatalf("default = %q, want 0", got)
	}
	if got := output.Values["mute"]; got != "0" {
		t.Fatalf("mute = %q, want 0", got)
	}
	if got := output.Values["volume"]; got != "50" {
		t.Fatalf("volume = %q, want 50", got)
	}
	if output.Loop() {
		t.Fatal("Loop() = true, want false")
	}
}

func TestOutputSetNormalizesBooleans(t *testing.T) {
	output := NewOutputFactory("speaker").(*Output)

	if !output.Set("name", "Studio Speakers") {
		t.Fatal("expected name config to be accepted")
	}
	if got := output.Config["name"]; got != "studio speakers" {
		t.Fatalf("name = %q, want studio speakers", got)
	}
	if output.Set("socks", "on") {
		t.Fatal("expected unknown socks key to be rejected")
	}

	if !output.Set("default", "2") {
		t.Fatal("expected positive numeric value to be accepted")
	}
	if got := output.Values["default"]; got != "1" {
		t.Fatalf("default = %q, want 1", got)
	}

	if !output.Set("mute", "YES") {
		t.Fatal("expected yes to be accepted")
	}
	if got := output.Values["mute"]; got != "1" {
		t.Fatalf("mute = %q, want 1", got)
	}
	if !output.Set("mute", "true") {
		t.Fatal("expected setting mute to its existing value to succeed")
	}

	if !output.Set("mute", "off") {
		t.Fatal("expected off to be accepted")
	}
	if got := output.Values["mute"]; got != "0" {
		t.Fatalf("mute = %q, want 0", got)
	}

	if !output.Set("mute", "sometimes") {
		t.Fatal("expected an unsupported boolean value for a known key to be accepted")
	}
	if got := output.Values["mute"]; got != "0" {
		t.Fatalf("invalid boolean input should be stored as 0, got %q", got)
	}
}

func TestOutputTracksConfiguredStartupState(t *testing.T) {
	output := NewOutputFactory("speaker").(*Output)
	if output.volumeConfigured || output.muteConfigured {
		t.Fatal("new Output should not treat defaults as configured startup values")
	}
	if !output.Set("volume", "74") {
		t.Fatal("expected volume to be accepted")
	}
	if !output.Set("mute", "1") {
		t.Fatal("expected mute to be accepted")
	}
	if !output.volumeConfigured || !output.muteConfigured {
		t.Fatal("explicit volume/mute settings should be tracked")
	}
}

func TestOutputSetDeviceNameAlias(t *testing.T) {
	output := NewOutputFactory("speaker").(*Output)

	if !output.Set("device", "Studio Speakers") {
		t.Fatal("expected legacy device alias to be accepted")
	}
	if got := output.Config["name"]; got != "studio speakers" {
		t.Fatalf("name = %q, want studio speakers", got)
	}
	if _, exists := output.Config["device"]; exists {
		t.Fatal("device should not be stored as an Output configuration key")
	}
}

func TestOutputVolume(t *testing.T) {
	output := NewOutputFactory("speaker").(*Output)

	if !output.Set("volume", "25") {
		t.Fatal("expected volume runtime value to be accepted")
	}
	if got := output.Values["volume"]; got != "25" {
		t.Fatalf("volume = %q, want 25", got)
	}

	if !output.Set("volume", "125") {
		t.Fatal("expected over-range volume to be accepted and clamped")
	}
	if got := output.Values["volume"]; got != "100" {
		t.Fatalf("volume = %q, want 100", got)
	}

	if !output.Set("volume", "-5") {
		t.Fatal("expected negative volume to be accepted and clamped")
	}
	if got := output.Values["volume"]; got != "0" {
		t.Fatalf("volume = %q, want 0", got)
	}

	if output.Set("volume", "not-a-number") {
		t.Fatal("expected invalid numeric volume to be rejected")
	}
	if got := output.Values["volume"]; got != "0" {
		t.Fatalf("invalid volume changed state: got %q, want 0", got)
	}
}

func TestOutputSetValueAlias(t *testing.T) {
	output := NewOutputFactory("speaker").(*Output)

	if !output.Set("value", "74") {
		t.Fatal("expected value alias to be accepted")
	}
	if _, exists := output.Values["value"]; exists {
		t.Fatal("value should not be stored as an Output runtime value")
	}
	if got := output.Values["volume"]; got != "74" {
		t.Fatalf("volume = %q, want 74", got)
	}
}
