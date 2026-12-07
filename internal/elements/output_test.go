// output_test.go - Tests for the default audio output element
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

package elements

import "testing"

func TestNewOutputElement(t *testing.T) {
	output := NewOutputElement("speaker").(*Output)

	if got, want := output.GetKey(), "output/speaker"; got != want {
		t.Fatalf("GetKey() = %q, want %q", got, want)
	}
	if got := output.Config["device"]; got != "" {
		t.Fatalf("device config = %q, want empty", got)
	}
	if got := output.Values["default"]; got != "0" {
		t.Fatalf("default = %q, want 0", got)
	}
	if got := output.Values["mute"]; got != "0" {
		t.Fatalf("mute = %q, want 0", got)
	}
	if output.Loop() {
		t.Fatal("Loop() = true, want false")
	}
}

func TestOutputSetNormalizesBooleans(t *testing.T) {
	output := NewOutputElement("speaker").(*Output)

	if !output.Set("device", "Studio Speakers") {
		t.Fatal("expected device config to be accepted")
	}
	if got := output.Config["device"]; got != "Studio Speakers" {
		t.Fatalf("device = %q, want Studio Speakers", got)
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
