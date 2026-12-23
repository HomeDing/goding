// volume_test.go - Unit tests for VolumeElement
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

package elements

import (
	"reflect"
	"testing"
)

func TestRegisteredElementFactories(t *testing.T) {
	tests := []struct {
		typeName string
		id       string
		key      string
	}{
		{typeName: "VOLUME", id: "factory-volume", key: "volume/factory-volume"},
		{typeName: "midi", id: "factory-midi", key: "midi/factory-midi"},
	}

	for _, test := range tests {
		element, err := NewElement(test.typeName, test.id)
		if err != nil {
			t.Fatalf("NewElement(%q) returned error: %v", test.typeName, err)
		}
		if got := element.GetKey(); got != test.key {
			t.Errorf("NewElement(%q).GetKey() = %q, want %q", test.typeName, got, test.key)
		}
	}

	if _, err := NewElement("unknown", "id"); err == nil {
		t.Fatal("NewElement() expected an error for an unregistered type")
	}

	if got, want := FactoryNames(), []string{"device", "keyboard", "midi", "output", "volume", "window"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("FactoryNames() = %v, want %v", got, want)
	}
}

func TestNewVolumeFactory(t *testing.T) {
	volume := NewVolumeFactory("speaker1").(*Volume)

	if got := volume.GetKey(); got != "volume/speaker1" {
		t.Fatalf("expected key to be %q, got %q", "volume/speaker1", got)
	}

	// Check default configuration values
	if got, want := volume.Config["min"], "0"; got != want {
		t.Fatalf("expected min config %q, got %q", want, got)
	}

	if got, want := volume.Config["max"], "100"; got != want {
		t.Fatalf("expected max config %q, got %q", want, got)
	}

	if got, want := volume.Values["value"], "50"; got != want {
		t.Fatalf("expected value in Values map %q, got %q", want, got)
	}
	if got, want := volume.Values["volume"], "50"; got != want {
		t.Fatalf("expected volume in Values map %q, got %q", want, got)
	}
}

func TestVolumeElementSet(t *testing.T) {
	volume := NewVolumeFactory("speaker2").(*Volume)

	if ok := volume.Set("value", "75"); !ok {
		t.Fatal("expected Set to return true when changing value")
	}

	if got := volume.Values["value"]; got != "75" {
		t.Fatalf("expected Values value %q after Set, got %q", "75", got)
	}

	if ok := volume.Set("value", "75"); !ok {
		t.Fatal("expected Set to return true even when value is unchanged")
	}

	if ok := volume.Set("value", "500"); !ok {
		t.Fatal("expected Set to return true when value is changed")
	}

	if got := volume.Values["value"]; got != "100" {
		t.Fatalf("expected Values value to be constraint to max 100 after Set, got %q", got)
	}
	if ok := volume.Set("volume", "25"); !ok {
		t.Fatal("expected volume runtime value to be accepted")
	}
	if got := volume.Values["value"]; got != "25" {
		t.Fatalf("expected value alias to update to 25, got %q", got)
	}
	if got := volume.Values["volume"]; got != "25" {
		t.Fatalf("expected volume runtime value to be 25, got %q", got)
	}

	if ok := volume.Set("unknown", "10"); ok {
		t.Fatal("expected Set to return false for an unknown config key")
	}
}

func TestEndpointIdentifiers(t *testing.T) {
	volume := NewVolumeFactory("test02").(*Volume)

	if ok := volume.Set("endpoint", "out:con"); !ok {
		t.Fatal("expected out:con to be usable as endpoint identifier")
	}

	if ok := volume.Set("endpoint", "in:con"); !ok {
		t.Fatal("expected in:con to be usable as endpoint identifier")
	}

	if ok := volume.Set("endpoint", "app:edge"); !ok {
		t.Fatal("expected app:edge to be usable as endpoint identifier")
	}

	if ok := volume.Set("endpoint", "no:edges"); ok {
		t.Fatal("expected no:edges to be rejected as endpoint identifier")
	}

}

func TestVolumeElementLoopAndState(t *testing.T) {
	volume := NewVolumeFactory("speaker1").(*Volume)

	if got := volume.Loop(); got {
		t.Fatalf("expected Loop to return false, got %v", got)
	}

	state := volume.State()
	if len(state) == 0 {
		t.Fatalf("expected State to return a non-empty map, got %v", state)
	}
}

func TestVolumeElementRejectsInvalidValue(t *testing.T) {
	volume := NewVolumeFactory("speaker1").(*Volume)

	if ok := volume.Set("value", "not-a-number"); ok {
		t.Fatal("expected Set to reject invalid numeric values")
	}

	if got := volume.Values["value"]; got != "50" {
		t.Fatalf("expected Values value to remain %q after invalid Set, got %q", "50", got)
	}
}
