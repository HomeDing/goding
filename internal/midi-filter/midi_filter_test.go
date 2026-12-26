// midi_filter_test.go - Tests for MIDI message filtering
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

package midifilter

import (
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		text    string
		message string
		min     uint8
		max     uint8
	}{
		{text: "[2]CC74", message: "[2]cc74", min: 0, max: 127},
		{text: "[2] CC 74,1-127", message: "[2]cc74", min: 1, max: 127},
		{text: "[2] CC 74,1-", message: "[2]cc74", min: 1, max: 127},
		{text: "[2] CC 74,-127", message: "[2]cc74", min: 0, max: 127},
		{text: "[2] CC 74,0-0", message: "[2]cc74", min: 0, max: 0},
	}

	for _, test := range tests {
		t.Run(test.text, func(t *testing.T) {
			filter, err := Parse(test.text)
			if err != nil {
				t.Fatalf("Parse(%q) returned error: %v", test.text, err)
			}
			if filter.Message != test.message || filter.Min != test.min || filter.Max != test.max {
				t.Fatalf("Parse(%q) = %+v, want message=%q min=%d max=%d", test.text, filter, test.message, test.min, test.max)
			}
		})
	}
}

func TestParseRejectsInvalidRanges(t *testing.T) {
	for _, text := range []string{
		"[2] CC 74,128-127",
		"[2] CC 74,100-10",
		"[2] CC 74,1",
		"[2] CC 74,-",
		"[2] CC 74,128-",
		"",
	} {
		if _, err := Parse(text); err == nil {
			t.Errorf("Parse(%q) expected an error", text)
		}
	}
}

func TestFilterMatches(t *testing.T) {
	filter, err := Parse("[2] CC 74,1-127")
	if err != nil {
		t.Fatal(err)
	}

	if !filter.Matches("[2] cc74", 1) || !filter.Matches("[2] cc 74", 127) {
		t.Fatal("expected inclusive range boundaries to match")
	}
	if filter.Matches("[2] cc74", 0) {
		t.Fatal("expected value below minimum not to match")
	}
	if filter.Matches("[3] cc74", 64) {
		t.Fatal("expected different channel not to match")
	}
}

func TestRegistryFind(t *testing.T) {
	registry := &Registry{}
	if err := registry.Register("[2] CC 74,1-63", "output/main?value=1"); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register("[2] CC 74,64-127", "output/main?value=2"); err != nil {
		t.Fatal(err)
	}

	action, ok := registry.Find("[2] CC 74", 64)
	if !ok || action != "output/main?value=2" {
		t.Fatalf("Find(64) = %q, %v", action, ok)
	}
	action, ok = registry.Find("[2] CC 74", 0)
	if ok {
		t.Fatalf("Find(0) = %q, true, want no match", action)
	}
}

func TestPackageRegistry(t *testing.T) {
	actionsRegistry = Registry{}
	if err := Register("[2] CC 74,64-127", "session/main?value=64"); err != nil {
		t.Fatal(err)
	}
	action, ok := Find("[2] CC 74", 64)
	if !ok || action != "session/main?value=64" {
		t.Fatalf("Find(64) = %q, %v", action, ok)
	}
}

// End.
