// config_test.go - Tests for configuration JSON loading
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

package config

import (
	"reflect"
	"testing"

	"github.com/HomeDing/goding/internal/elements"
	"github.com/HomeDing/goding/internal/elements/registry"
	"github.com/HomeDing/goding/internal/global"
)

func TestUnmarshalConfig(t *testing.T) {
	tests := []struct {
		name     string
		data     string
		expected Config
	}{
		{
			name: "element properties",
			data: `{ "Element": { "e1": { "key1": "value1", "key2": "value2" } } }`,
			expected: Config{ElementTypes: map[string]ElementType{
				"Element": {Elements: map[string]Element{
					"e1": {Properties: map[string]string{"key1": "value1", "key2": "value2"}},
				}},
			}},
		},
		{
			name: "output",
			data: `{ "Output": { "main": { "name": "con", "volume": "50" } } }`,
			expected: Config{ElementTypes: map[string]ElementType{
				"Output": {Elements: map[string]Element{
					"main": {Properties: map[string]string{"name": "con", "volume": "50"}},
				}},
			}},
		},
		{
			name: "midi",
			data: `{ "midi": { "K5": { "message": "[14] CC 74", "onMessage": "output/main?value=$v" } } }`,
			expected: Config{ElementTypes: map[string]ElementType{
				"midi": {Elements: map[string]Element{
					"K5": {Properties: map[string]string{"message": "[14] CC 74", "onMessage": "output/main?value=$v"}},
				}},
			}},
		},
		{
			name: "multiple types and elements",
			data: `{ "Session": { "bee": { "name": "bee", "volume": "20" } }, "midi": { "K7": { "message": "[14] CC 76" } } }`,
			expected: Config{ElementTypes: map[string]ElementType{
				"Session": {Elements: map[string]Element{
					"bee": {Properties: map[string]string{"name": "bee", "volume": "20"}},
				}},
				"midi": {Elements: map[string]Element{
					"K7": {Properties: map[string]string{"message": "[14] CC 76"}},
				}},
			}},
		},
		{
			name: "scene array",
			data: `{ "scene": { "day": { "steps": ["light/ceiling?value=1", "light/wall?value=1"], "delay": "1s" } } }`,
			expected: Config{ElementTypes: map[string]ElementType{
				"scene": {Elements: map[string]Element{
					"day": {
						Properties: map[string]string{
							"delay": "1s",
							"steps": `["light/ceiling?value=1","light/wall?value=1"]`,
						},
						Arrays: map[string][]string{"steps": {"light/ceiling?value=1", "light/wall?value=1"}},
					},
				}},
			}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			Storage = Config{}
			if err := unmarshalConfig(test.data); err != nil {
				t.Fatalf("unmarshalConfig() returned error: %v", err)
			}
			if !reflect.DeepEqual(Storage, test.expected) {
				t.Fatalf("Storage mismatch:\n got: %#v\nwant: %#v", Storage, test.expected)
			}
			if got := RawJSON(); got != test.data {
				t.Fatalf("RawJSON() = %q, want %q", got, test.data)
			}
		})
	}
}

func TestCreateElementsReusesExistingElement(t *testing.T) {
	existing, err := elements.NewElement("device", "0")
	if err != nil {
		t.Fatalf("NewElement(device/0) returned error: %v", err)
	}
	registry.Register(existing)

	configuration := Config{ElementTypes: map[string]ElementType{
		"device": {Elements: map[string]Element{
			"0": {Properties: map[string]string{"log": "startup"}},
		}},
	}}

	configuration.CreateElements()

	configured := registry.Find("device", "0")
	if configured == nil {
		t.Fatal("expected existing device/0 to remain registered")
	}
	if configured != existing {
		t.Fatal("expected CreateElements to reuse the existing device/0 instance")
	}
	if got := configured.Get("log"); got != "" {
		t.Fatalf("log action must not be stored in Config or Values, got %q", got)
	}
}

func TestCreateElementsUsesFactoriesAndRegistersConfiguredElement(t *testing.T) {
	const elementID = "config-factory-test"
	configuration := Config{ElementTypes: map[string]ElementType{
		"Output": {Elements: map[string]Element{
			elementID: {Properties: map[string]string{"volume": "73"}},
		}},
	}}

	configuration.CreateElements()

	element := registry.Find("output", elementID)
	if element == nil {
		t.Fatal("expected configured element to be registered")
	}
	if got := element.Get("volume"); got != "73" {
		t.Fatalf("registered element value = %q, want %q", got, "73")
	}
}

func TestCreateElementsCallsSceneSetWithStepsArray(t *testing.T) {
	previousConfigMode := global.ConfigMode
	global.ConfigMode = true
	defer func() { global.ConfigMode = previousConfigMode }()

	const elementID = "config-scene-test"
	configuration := Config{ElementTypes: map[string]ElementType{
		"scene": {Elements: map[string]Element{
			elementID: {
				Properties: map[string]string{
					"steps": `["light/ceiling?value=1","light/wall?value=1"]`,
					"delay": "1s",
				},
				Arrays: map[string][]string{
					"steps": {"light/ceiling?value=1", "light/wall?value=1"},
				},
			},
		}},
	}}

	configuration.CreateElements()

	scene := registry.Find("scene", elementID)
	if scene == nil {
		t.Fatal("expected scene element to be registered")
	}
	if got, want := scene.Get("steps"), `["light/ceiling?value=1","light/wall?value=1"]`; got != want {
		t.Fatalf("scene steps = %q, want %q", got, want)
	}
	if got, want := scene.Get("delay"), "1s"; got != want {
		t.Fatalf("scene delay = %q, want %q", got, want)
	}
}

// End.
