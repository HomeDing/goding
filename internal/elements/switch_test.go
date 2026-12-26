// switch_test.go - Tests for the Switch element implementation
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

package elements

import (
	"reflect"
	"testing"

	"github.com/HomeDing/goding/internal/global"
)

func TestSwitchFactory(t *testing.T) {
	element := NewSwitchFactory("light").(*Switch)
	if element.GetKey() != "switch/light" {
		t.Fatalf("GetKey() = %q, want switch/light", element.GetKey())
	}
	if element.Get("value") != "0" {
		t.Fatalf("initial value = %q, want 0", element.Get("value"))
	}
}

func TestSwitchSetAndToggle(t *testing.T) {
	previousConfigMode := global.ConfigMode
	global.ConfigMode = true

	element := NewSwitchFactory("hall").(*Switch)
	element.Set("value", "0")
	element.Set("onvalue", "digitalout/led?value=$v")
	element.Set("onhigh", "device/0?log=high")
	element.Set("onlow", "device/0?log=low")
	global.ConfigMode = false
	defer func() { global.ConfigMode = previousConfigMode }()

	var queued []string
	element.addAction = func(action string) {
		queued = append(queued, action)
	}

	element.Set("value", "1")
	element.Set("toggle", "1")
	element.Set("toggle", "1")
	element.Set("value", "1")

	want := []string{
		"digitalout/led?value=1",
		"device/0?log=high",
		"digitalout/led?value=0",
		"device/0?log=low",
		"digitalout/led?value=1",
		"device/0?log=high",
	}
	if !reflect.DeepEqual(queued, want) {
		t.Fatalf("queued actions = %v, want %v", queued, want)
	}
}

func TestSwitchValueUsesOnlyZeroAsLow(t *testing.T) {
	previousConfigMode := global.ConfigMode
	global.ConfigMode = false
	defer func() { global.ConfigMode = previousConfigMode }()

	element := NewSwitchFactory("test").(*Switch)
	element.Set("value", "0")
	element.Set("value", "4")

	if element.Get("value") != "1" {
		t.Fatalf("value = %q, want 1", element.Get("value"))
	}
	element.Set("value", "0")
	if element.Get("value") != "0" {
		t.Fatalf("value = %q, want 0", element.Get("value"))
	}
}

// End.
