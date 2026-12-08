// base_test.go - Tests for the shared BaseElement implementation
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

package elements

import (
	"testing"

	"github.com/HomeDing/goding/internal/global"
)

func TestNewBaseFactoryInitializesDefaults(t *testing.T) {
	el := NewBaseFactory("lamp", "kitchen")

	if got := el.GetKey(); got != "lamp/kitchen" {
		t.Fatalf("expected key %q, got %q", "lamp/kitchen", got)
	}

	if got := el.Get("missing"); got != "" {
		t.Fatalf("expected empty value for missing key, got %q", got)
	}

	if got := el.State()["active"]; got != "0" {
		t.Fatalf("expected active state to be 0, got %q", got)
	}

	if got := el.Loop(); got {
		t.Fatalf("expected Loop to return false")
	}

}

func TestBaseElementSetTracksKnownKeys(t *testing.T) {
	el := NewBaseFactory("lamp", "office")
	el.Config["name"] = "initial"

	if ok := el.Set("name", "desk"); !ok {
		t.Fatal("expected Set to return true for a known config key")
	}

	if got := el.Get("name"); got != "desk" {
		t.Fatalf("expected Get to return %q, got %q", "desk", got)
	}

	if ok := el.Set("name", "desk"); !ok {
		t.Fatal("expected Set to return true even when unchanged")
	}

	el.Values["level"] = "5"
	if ok := el.Set("level", "10"); !ok {
		t.Fatal("expected Set to return true for a known value key")
	}

	if got := el.Get("level"); got != "10" {
		t.Fatalf("expected Get to return %q, got %q", "10", got)
	}
}

func TestBaseElementRejectsUnknownKeys(t *testing.T) {
	el := NewBaseFactory("lamp", "hall")

	if ok := el.Set("unknown", "value"); ok {
		t.Fatal("expected Set to return false for unknown keys")
	}

	if got := el.Get("unknown"); got != "" {
		t.Fatalf("expected Get to return empty string for unknown key, got %q", got)
	}
}

func TestBaseElementSetHandlesLifecycleKeys(t *testing.T) {
	el := NewBaseFactory("lamp", "lobby")

	if ok := el.Set("start", "1"); !ok {
		t.Fatal("expected Set to recognize the start key")
	}
	if !el.IsActive() {
		t.Fatal("expected start to activate the element")
	}
	if got := el.Values["active"]; got != "1" {
		t.Fatalf("expected active value to be 1, got %q", got)
	}

	if ok := el.Set("stop", "1"); !ok {
		t.Fatal("expected Set to recognize the stop key")
	}
	if el.IsActive() {
		t.Fatal("expected stop to deactivate the element")
	}
	if got := el.Values["active"]; got != "0" {
		t.Fatalf("expected active value to be 0, got %q", got)
	}
}

func TestBaseSetRejectsConfigChangesAfterConfigMode(t *testing.T) {
	previousConfigMode := global.ConfigMode
	global.ConfigMode = true
	defer func() { global.ConfigMode = previousConfigMode }()

	element := NewBaseFactory("lamp", "config-lock")
	element.Config["name"] = "initial"
	element.Values["status"] = "off"
	global.ConfigMode = false

	if !element.Set("name", "changed") {
		t.Fatal("expected known Config key to remain recognized")
	}
	if got := element.Config["name"]; got != "initial" {
		t.Fatalf("Config value changed after config mode: got %q, want initial", got)
	}
	if !element.Set("status", "on") {
		t.Fatal("expected runtime Value key to remain writable")
	}
	if got := element.Values["status"]; got != "on" {
		t.Fatalf("runtime Value = %q, want on", got)
	}
}

func TestParseBool(t *testing.T) {
	tests := []struct {
		value string
		want  bool
	}{
		{value: "1", want: true},
		{value: "2", want: true},
		{value: "0.5", want: true},
		{value: "true", want: true},
		{value: "YES", want: true},
		{value: "On", want: true},
		{value: "0", want: false},
		{value: "false", want: false},
		{value: "NO", want: false},
		{value: "Off", want: false},
		{value: "-1", want: false},
	}

	for _, test := range tests {
		got := parseBool(test.value)
		if got != test.want {
			t.Errorf("ParseBool(%q) = %t, want %t", test.value, got, test.want)
		}
	}

	if parseBool("sometimes") {
		t.Fatal("ParseBool() = true for an unsupported value, want false")
	}
}

func TestBaseElementSetBoolStoresConfigAndValue(t *testing.T) {
	el := NewBaseFactory("lamp", "boolean")
	el.Config["enabled"] = "0"
	el.Values["running"] = "0"

	if !el.SetBool("enabled", true) {
		t.Fatal("expected SetBool to update a known config key")
	}
	if got := el.Config["enabled"]; got != "1" {
		t.Fatalf("expected config bool to be stored as 1, got %q", got)
	}
	if !el.SetBool("running", false) {
		t.Fatal("expected SetBool to update a known value key")
	}
	if got := el.Values["running"]; got != "0" {
		t.Fatalf("expected runtime bool to be stored as 0, got %q", got)
	}
	if el.SetBool("missing", true) {
		t.Fatal("expected SetBool to reject an unknown key")
	}
}
