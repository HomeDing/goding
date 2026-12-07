// midiServices.go - MIDI and audio REST services
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

// Package midi provides access to Windows MIDI input devices and related HTTP services.
package midi

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/HomeDing/goding/internal/audio"
)

// RegisterHTTPHandlers registers MIDI and audio REST routes through the server package.
func RegisterHTTPHandlers(handle func(string, http.Handler)) {
	handle("GET /api/midi/devices", HandleListDevices())
	handle("GET /api/sessions", HandleListSessions())
	handle("GET /api/midi/lastmessage", HandleLastMessage())
}

// HandleListDevices returns all MIDI input devices.
func HandleListDevices() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Debug("http.HandleListDevices")
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(ListInputDevices()); err != nil {
			slog.Error("failed to encode MIDI devices", "error", err)
		}
	}
}

// HandleListSessions returns all audio sessions on the default output device.
func HandleListSessions() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Debug("http.HandleListSessions")
		sessions, err := audio.ListSessions()
		if err != nil {
			http.Error(w, "failed to list audio sessions", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(sessions); err != nil {
			slog.Error("failed to encode audio sessions", "error", err)
		}
	}
}

// HandleLastMessage returns the latest received MIDI message.
func HandleLastMessage() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Debug("http.HandleLastMessage")
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]string{
			"lastMessage": GetLastMessage(),
		}); err != nil {
			slog.Error("failed to encode latest MIDI message", "error", err)
		}
	}
}
