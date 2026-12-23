// session.go - Windows application audio session element implementation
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

// Session controls the volume and mute state of an application audio session.
type Session struct {
	Base
	findSession      func(string) *audio.SessionInfo
	volumeConfigured bool
	muteConfigured   bool
}

// init registers the Session element type with the element factory.
func init() {
	RegisterFactory("session", NewSessionFactory)
}

// NewSessionFactory creates a Session element with default session settings.
func NewSessionFactory(elementID string) common.Element {
	e := &Session{
		Base:        *NewBaseFactory("session", elementID),
		findSession: audio.FindSession,
	}
	e.Config["name"] = ""
	e.Config["osd"] = "1"
	e.Values["volume"] = "50"
	e.Values["mute"] = "0"
	return e
}

// applyVolume resolves the configured session and sets its volume.
func (e *Session) applyVolume(volume int) bool {
	name := e.Config["name"]
	if name == "" {
		slog.Warn("session name is empty", "element", e.GetKey())
		return false
	}

	session := e.findSession(name)
	if session == nil {
		slog.Warn("audio session not found", "element", e.GetKey(), "name", name)
		return false
	}
	if err := setSessionVolume(session, volume, e.Config["osd"] == "1"); err != nil {
		slog.Warn("failed to set audio session volume", "element", e.GetKey(), "name", name, "volume", volume, "error", err)
	}
	return true
}

// applyMute resolves the configured session and sets its mute state.
func (e *Session) applyMute(muted bool) bool {
	name := e.Config["name"]
	if name == "" {
		slog.Warn("session name is empty", "element", e.GetKey())
		return false
	}

	session := e.findSession(name)
	if session == nil {
		slog.Warn("audio session not found", "element", e.GetKey(), "name", name)
		return false
	}
	if err := setSessionMute(session, muted); err != nil {
		slog.Warn("failed to set audio session mute", "element", e.GetKey(), "name", name, "muted", muted, "error", err)
	}
	return true
}

// applyStartupState applies explicit state or reads current session state.
func (e *Session) applyStartupState() {
	name := e.Config["name"]
	if name == "" {
		slog.Warn("session name is empty", "element", e.GetKey())
		return
	}
	session := e.findSession(name)
	if session == nil {
		slog.Warn("audio session not found", "element", e.GetKey(), "name", name)
		return
	}

	if e.volumeConfigured {
		if volume, err := strconv.Atoi(e.Values["volume"]); err == nil {
			e.applyVolume(clampVolume(volume))
		}
	} else if volume, err := session.GetVolume(); err == nil {
		e.Values["volume"] = strconv.Itoa(clampVolume(volume))
	}

	if e.muteConfigured {
		e.applyMute(e.Values["mute"] == "1")
	} else if muted, err := session.GetMute(); err == nil {
		e.Values["mute"] = "0"
		if muted {
			e.Values["mute"] = "1"
		}
	}
}

// Set applies Session configuration and runtime actions.
func (e *Session) Set(key, value string) bool {
	slog.Debug("session.set", "element", e.GetKey(), "key", key, "value", value)
	if key == "value" {
		key = "volume"
	}

	switch key {
	case "name":
		normalized := strings.ToLower(strings.TrimSpace(value))
		if !e.Base.Set(key, normalized) {
			return false
		}
		if e.isActive {
			e.applyStartupState()
		}
		return true

	case "volume":
		volume, ok := parseVolume(value)
		if !ok {
			return false
		}
		e.volumeConfigured = true
		if !e.Base.Set("volume", strconv.Itoa(volume)) {
			return false
		}
		if e.isActive {
			e.applyVolume(volume)
		}
		return true

	case "mute":
		e.muteConfigured = true
		muted := parseBool(value)
		e.Base.SetBool(key, muted)
		if e.isActive {
			e.applyMute(muted)
		}
		return true

	default:
		return e.Base.Set(key, value)
	}
} // Set()

// Start activates the Session element and applies configured volume and mute state.
func (e *Session) Start() {
	slog.Debug("session.start", "element", e.GetKey())
	e.Base.Start()
	e.applyStartupState()
}

// End.
