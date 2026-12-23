// audioServices.go - Audio REST services
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

// Package audio provides access to Windows audio devices and sessions.
package audio

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// RegisterHTTPHandlers registers audio REST routes through the server package.
func RegisterHTTPHandlers(handle func(string, http.Handler)) {
	handle("GET /api/audio/sessions", HandleListSessions())
	handle("GET /api/audio/input", HandleListInputDevices())
	handle("GET /api/audio/output", HandleListOutputDevices())
}

// HandleListSessions returns all application audio sessions on the default output device.
func HandleListSessions() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Debug("http.HandleListAudioSessions")
		sessions, err := ListSessions()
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

// HandleListInputDevices returns all active Windows input audio devices.
func HandleListInputDevices() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Debug("http.HandleListInputDevices")
		devices, err := ListDevices(Input)
		if err != nil {
			http.Error(w, "failed to list input audio devices", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(devices); err != nil {
			slog.Error("failed to encode input audio devices", "error", err)
		}
	}
}

// HandleListOutputDevices returns all active Windows output audio devices.
func HandleListOutputDevices() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Debug("http.HandleListOutputDevices")
		devices, err := ListDevices(Output)
		if err != nil {
			http.Error(w, "failed to list output audio devices", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(devices); err != nil {
			slog.Error("failed to encode output audio devices", "error", err)
		}
	}
}

// End.
