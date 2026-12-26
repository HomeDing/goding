// midi_test.go - Tests for the Midi element implementation
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

package elements

import (
	"testing"

	midifilter "github.com/HomeDing/goding/internal/midi-filter"
)

func TestMidiStartRegistersFilterDirectly(t *testing.T) {
	midi := NewMidiFactory("direct-filter").(*Midi)
	midi.Config["message"] = "[2] CC 74,1-127"
	midi.Config["onmessage"] = "output/main?value=$v"
	midi.Start()

	action, ok := midifilter.Find("[2] CC 74", 64)
	if !ok || action != "output/main?value=$v" {
		t.Fatalf("direct MIDI filter = %q, %v", action, ok)
	}
}

// End.
