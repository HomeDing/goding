// input.go - Windows audio input device element implementation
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
	"strings"

	"github.com/HomeDing/goding/internal/audio"
	"github.com/HomeDing/goding/internal/common"
)

// Input selects and controls a Windows audio input device.
type Input struct {
	Base
	deviceControl
	volumeConfigured bool
	muteConfigured   bool
}

// init registers the Input element type with the element factory.
func init() {
	RegisterFactory("input", NewInputFactory)
}

// NewInputFactory creates an Input element with its default configuration.
func NewInputFactory(elementID string) common.Element {
	e := &Input{Base: *NewBaseFactory("input", elementID)}
	e.Config["name"] = ""
	e.Config["osd"] = "1"
	e.Values["volume"] = "50"
	e.Values["mute"] = "0"
	return e
}

// Set applies input-device settings, storing only known configuration and runtime keys.
func (e *Input) Set(key, value string) bool {
	slog.Debug("input.set", "element", e.GetKey(), "key", key, "value", value)
	if key == "value" {
		key = "volume"
	}
	if key == "device" {
		key = "name"
	}

	switch key {
	case "name":
		normalized := strings.ToLower(strings.TrimSpace(value))
		if !e.Base.Set(key, normalized) {
			return false
		}
		e.clearDevice()
		e.applyConfiguredState()
		return true

	case "volume":
		volume, ok := parseVolume(value)
		if !ok {
			return false
		}
		e.volumeConfigured = true
		normalized := strconv.Itoa(volume)
		if !e.Base.Set("volume", normalized) {
			return false
		}
		if e.isActive {
			if device := e.getDevice(); device != nil {
				setDeviceVolume(e.GetKey(), "input", device, volume, e.Config["osd"] == "1")
			}
		}
		return true

	case "mute":
		e.muteConfigured = true
		muted := parseBool(value)
		e.Base.SetBool(key, muted)
		e.applyConfiguredState()
		return true

	default:
		return e.Base.Set(key, value)
	}
} // Set()

// Start resolves and applies the configured input-device state.
func (e *Input) Start() {
	slog.Debug("input.start", "element", e.GetKey())
	e.watchDeviceChanges()
	e.Base.Start()
	e.applyConfiguredState()
}

// watchDeviceChanges invalidates the cached input device after Windows audio changes.
func (e *Input) watchDeviceChanges() {
	e.deviceControl.watchDeviceChanges(func() {
		if e.isActive {
			e.applyConfiguredState()
		}
	})
}

// applyConfiguredState applies volume-independent configuration when the element is active.
func (e *Input) applyConfiguredState() {
	if e.isActive {
		device := e.getDevice()
		if device == nil {
			return
		}
		if e.volumeConfigured {
			if volume, err := strconv.Atoi(e.Values["volume"]); err == nil {
				setDeviceVolume(e.GetKey(), "input", device, clampVolume(volume), false)
			}
		} else if volume, err := device.GetVolume(); err == nil {
			e.Values["volume"] = strconv.Itoa(clampVolume(volume))
		}
		if e.muteConfigured {
			e.applyConfiguredMute()
		} else if muted, err := device.GetMute(); err == nil {
			e.Values["mute"] = "0"
			if muted {
				e.Values["mute"] = "1"
			}
		}
	}
}

// applyConfiguredMute applies the configured mute state to the resolved input device.
func (e *Input) applyConfiguredMute() {
	if !e.isActive {
		return
	}

	if device := e.getDevice(); device != nil {
		muted := e.Values["mute"] == "1"
		e.setMute(device, muted)
	}
}

// getDevice resolves the configured input device and caches it for later operations.
func (e *Input) getDevice() *audio.DeviceInfo {
	name := e.Config["name"]
	if name == "" {
		slog.Warn("input device name is not configured", "element", e.GetKey())
		return nil
	}
	return e.deviceControl.getDevice(func() (*audio.DeviceInfo, error) {
		device, err := audio.FindDevice(audio.Input, name)
		if err != nil {
			slog.Warn("input device not found", "element", e.GetKey(), "device", name, "error", err)
		}
		return device, err
	})
}

// setMute applies mute state directly to an input device.
func (e *Input) setMute(device *audio.DeviceInfo, muted bool) {
	setDeviceMute(e.GetKey(), "input", device, muted)
}

// End.
