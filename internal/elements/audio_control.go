// audio_control.go - Shared Windows audio control helpers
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
	"github.com/HomeDing/goding/internal/devicechange"
	"github.com/HomeDing/goding/internal/global"
)

// deviceControl caches a resolved audio endpoint and its device-change subscription.
type deviceControl struct {
	deviceMu        sync.Mutex
	device          *audio.DeviceInfo
	deviceWatchOnce sync.Once
}

// clearDevice invalidates the cached audio endpoint.
func (c *deviceControl) clearDevice() {
	c.deviceMu.Lock()
	c.device = nil
	c.deviceMu.Unlock()
}

// watchDeviceChanges subscribes once and invalidates the cached endpoint on changes.
func (c *deviceControl) watchDeviceChanges(onChange func()) {
	c.deviceWatchOnce.Do(func() {
		changes, _ := devicechange.Subscribe()
		go func() {
			for range changes {
				c.clearDevice()
				if onChange != nil {
					onChange()
				}
			}
		}()
	})
}

// getDevice returns the cached endpoint or resolves it through resolveDevice.
func (c *deviceControl) getDevice(resolveDevice func() (*audio.DeviceInfo, error)) *audio.DeviceInfo {
	c.deviceMu.Lock()
	defer c.deviceMu.Unlock()

	if c.device != nil {
		return c.device
	}

	device, err := resolveDevice()
	if err != nil {
		return nil
	}
	c.device = device
	return device
}

// clampVolume constrains a volume percentage to 0 through 100.
func clampVolume(volume int) int {
	if volume < 0 {
		return 0
	}
	if volume > 100 {
		return 100
	}
	return volume
}

// parseVolume parses and clamps a string volume percentage.
func parseVolume(value string) (int, bool) {
	volume, err := strconv.Atoi(value)
	if err != nil {
		return 0, false
	}
	return clampVolume(volume), true
}

// displayVolume updates the shared OSD when enabled and available.
func displayVolume(name string, volume int, enabled bool) {
	if !enabled || global.Display == nil {
		return
	}
	global.Display.SetHeading(name)
	global.Display.SetProgress(int32(volume))
	global.Display.SetMessage(strconv.Itoa(volume) + "%")
}

// setDeviceVolume sets and optionally displays an endpoint volume.
func setDeviceVolume(elementKey, kind string, device *audio.DeviceInfo, volume int, osd bool) {
	if device == nil {
		return
	}
	if err := device.SetVolume(volume); err != nil {
		slog.Warn("failed to set audio device volume", "element", elementKey, "kind", kind, "device", device.Name, "volume", volume, "error", err)
		return
	}
	displayVolume(device.Name, volume, osd)
}

// setDeviceMute applies mute state to an audio endpoint.
func setDeviceMute(elementKey, kind string, device *audio.DeviceInfo, muted bool) {
	if device == nil {
		return
	}
	if err := device.SetMute(muted); err != nil {
		slog.Warn("failed to set audio device mute", "element", elementKey, "kind", kind, "device", device.Name, "muted", muted, "error", err)
	}
}

// setSessionVolume sets and optionally displays an application session volume.
func setSessionVolume(session *audio.SessionInfo, volume int, osd bool) error {
	if session == nil {
		return nil
	}
	if err := session.SetVolume(volume); err != nil {
		return err
	}
	displayVolume(session.Name, volume, osd)
	return nil
}

// setSessionMute applies mute state to an application session.
func setSessionMute(session *audio.SessionInfo, muted bool) error {
	if session == nil {
		return nil
	}
	return session.SetMute(muted)
}

// End.
