// output.go - Windows default audio output device element
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

// Package elements contains implementations of UI/control elements used by GoDing.

package elements

import (
	"log/slog"
	"strconv"
	"sync"

	"github.com/HomeDing/goding/internal/audio"
	"github.com/HomeDing/goding/internal/common"
	"github.com/HomeDing/goding/internal/devicechange"
	"github.com/HomeDing/goding/internal/global"
)

// Output selects and controls a Windows audio output device.
type Output struct {
	Base
	deviceMu        sync.Mutex
	device          *audio.DeviceInfo
	deviceWatchOnce sync.Once
}

// register this element with the factory function for creating new instances.
func init() {
	RegisterFactory("output", NewOutputFactory)
}

// NewOutputFactory creates an Output element with its default configuration.
func NewOutputFactory(elementID string) common.Element {
	e := &Output{Base: *NewBaseFactory("output", elementID)}

	e.Config["device"] = ""   // "device" is the name of the output device to be controlled, e.g., "Speakers (Realtek(R) Audio)"
	e.Config["osd"] = "1"     // "osd" is a boolean indicating whether to show on-screen display (1) or not (0)
	e.Values["volume"] = "50" // initial volume level (0-100)
	e.Values["default"] = "0" // "default" is a boolean indicating whether this output device should be the default output device (1) or not (0)
	e.Values["mute"] = "0"    // "mute" is a boolean indicating whether this output device should be muted (1) or not (0)

	return e
}

// Set validates output settings, stores boolean values as 0 or 1, and applies active changes.
func (e *Output) Set(key, value string) bool {
	slog.Debug("output.set", "element", e.GetKey(), "key", key, "value", value)

	switch key {
	case "device":
		if !e.Base.Set(key, value) {
			return false
		}
		e.deviceMu.Lock()
		e.device = nil
		e.deviceMu.Unlock()
		e.applyConfiguredState()
		return true

	case "volume":
		volume, err := strconv.Atoi(value)
		if err != nil {
			return false
		}
		if volume < 0 {
			volume = 0
		} else if volume > 100 {
			volume = 100
		}

		if !e.Base.Set("volume", strconv.Itoa(volume)) {
			return false
		}
		if e.isActive {
			if device := e.getDevice(); device != nil {
				if err := device.SetVolume(volume); err != nil {
					slog.Warn("failed to set output device volume", "element", e.GetKey(), "device", device.Name, "volume", volume, "error", err)

				} else if e.Config["osd"] == "1" {
					global.Display.SetHeading(device.Name)
					global.Display.SetProgress(int32(volume))
					global.Display.SetMessage(strconv.Itoa(volume) + "%")

				}
			}
		}
		return true

	// boolean values are stored as 0 or 1, and applied to the device if active
	case "default", "mute":
		// make sure it is a boolean value, and store it as 0 or 1
		parsed := parseBool(value)
		e.Base.SetBool(key, parsed)
		e.applyConfiguredState()
		return true

	default:
		return e.Base.Set(key, value)
	}
} // Set()

// Start resolves the configured output device and applies any requested state.
func (e *Output) Start() {
	slog.Debug("output.start", "element", e.GetKey())
	e.watchDeviceChanges()
	e.Base.Start()
	if volume, err := strconv.Atoi(e.Values["volume"]); err == nil {
		if device := e.getDevice(); device != nil {
			if err := device.SetVolume(volume); err != nil {
				slog.Warn("failed to set output device volume", "element", e.GetKey(), "device", device.Name, "volume", volume, "error", err)
			}
		}
	}
	e.applyConfiguredState()
}

func (e *Output) watchDeviceChanges() {
	e.deviceWatchOnce.Do(func() {
		changes, _ := devicechange.Subscribe()
		go func() {
			for range changes {
				e.deviceMu.Lock()
				e.device = nil
				e.deviceMu.Unlock()
			}
		}()
	})
}

// Loop has no recurring work for an output device element.
// applyConfiguredState applies the configured output device and its value/mute state if the element is active.
func (e *Output) applyConfiguredState() {
	if e.isActive {
		device := e.getDevice()

		if device != nil {
			if e.Values["default"] == "1" {
				e.setDefault(device)
				e.Base.SetBool("default", false) // reset the default flag after applying it
			}
			e.setMute(device, e.Values["mute"] == "1")
		}
	}
}

// getDevice resolves the configured output device and caches it for future use.
func (e *Output) getDevice() *audio.DeviceInfo {
	e.deviceMu.Lock()
	defer e.deviceMu.Unlock()
	if e.device != nil {
		return e.device
	}

	name := e.Config["device"]
	if name == "" {
		slog.Warn("output device name is not configured", "element", e.GetKey())
		return nil
	}

	device, err := audio.FindDevice(audio.Output, name)
	if err != nil {
		slog.Warn("output device not found", "element", e.GetKey(), "device", name, "error", err)
		return nil
	}
	e.device = device
	return device
}

func (e *Output) setDefault(device *audio.DeviceInfo) {
	if err := device.SetDefault(); err != nil {
		slog.Warn("failed to set default output device", "element", e.GetKey(), "device", device.Name, "error", err)
	}
}

func (e *Output) setMute(device *audio.DeviceInfo, muted bool) {
	if err := device.SetMute(muted); err != nil {
		slog.Warn("failed to set output device mute", "element", e.GetKey(), "device", device.Name, "muted", muted, "error", err)
	}
}

// End.
