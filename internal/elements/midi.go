// midi.go - Midi Receiver element implementation
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

package elements

import (
	"log/slog"

	"github.com/HomeDing/goding/internal/common"
	midifilter "github.com/HomeDing/goding/internal/midi-filter"
)

type Midi struct {
	Base
}

// init registers the Midi element type with the element factory.
// init() is called by the go runtime before main() and before any other package-level variables are initialized.
func init() {
	RegisterFactory("midi", NewMidiFactory)
} // init()

// NewMidiFactory creates a Midi element with its default configuration values.
func NewMidiFactory(elementId string) common.Element {
	var newElement *Midi = &Midi{
		Base: *NewBaseFactory("midi", elementId)}

	// set known configuration parameters
	newElement.Config["message"] = ""
	newElement.Config["onmessage"] = ""

	return newElement
} // NewMidiFactory()

// Set overrides the base element setter to validate midi receiver specific values
// and apply them to the system.
func (e *Midi) Set(key, value string) bool {
	// slog.Debug("midi.set", "element", e.GetKey(), "key", key, "value", value)

	// call the base Set method to handle known keys
	changed := e.Base.Set(key, value)
	return changed
} // Set()

// Start initializes the Midi element and registers it with the midi receiver.
func (e *Midi) Start() {
	slog.Debug("midi.start", "element", e.GetKey())

	if err := midifilter.Register(e.Config["message"], e.Config["onmessage"]); err != nil {
		slog.Error("invalid midi action filter", "element", e.GetKey(), "midiMsg", e.Config["message"], "action", e.Config["onmessage"], "error", err)
	}

	// Start the base element to ensure any base initialization is performed
	e.Base.Start()
} // Start()

// End.
