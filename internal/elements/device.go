// device.go - Device element with structured log output
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

// Package elements contains implementations of UI/control elements used by GoDing.
package elements

import (
	"fmt"
	"log/slog"

	"github.com/HomeDing/goding/internal/common"
	"github.com/HomeDing/goding/internal/global"
)

// Device provides generic device actions. Its log action writes structured log output.
type Device struct {
	Base
}

func init() {
	RegisterFactory("device", NewDeviceElement)
}

// NewDeviceElement creates a Device element with default logging configuration.
func NewDeviceElement(elementID string) common.Element {
	e := &Device{Base: *newBaseElement("device", elementID)}
	e.Values["log"] = ""
	return e
}

// Set applies configuration or writes a log action.
func (e *Device) Set(key, value string) bool {
	slog.Debug("device.set", "element", e.GetKey(), "key", key, "value", value)

	switch key {
	case "log":
		// "log" is a special action key that writes structured log output.
		if global.HasTerminal {
			fmt.Println(value)
		}
		return true

	default:
		return e.Base.Set(key, value)
	}
}

// Start activates the Device element.
func (e *Device) Start() {
	slog.Debug("device.start", "element", e.GetKey())
	e.Base.Start()
}

// End.
