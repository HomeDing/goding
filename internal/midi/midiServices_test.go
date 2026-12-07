// midiServices_test.go - Tests for MIDI REST services
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

package midi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleLastMessage(t *testing.T) {
	SetLastMessage("[12] CC 60")

	request := httptest.NewRequest(http.MethodGet, "/api/midi/lastmessage", nil)
	response := httptest.NewRecorder()
	HandleLastMessage().ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got, want := response.Header().Get("Content-Type"), "application/json"; got != want {
		t.Fatalf("Content-Type = %q, want %q", got, want)
	}
	if got, want := response.Body.String(), "{\"lastMessage\":\"[12] CC 60\"}\n"; got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
}

func TestRegisterHTTPHandlers(t *testing.T) {
	registered := make(map[string]http.Handler)
	RegisterHTTPHandlers(func(pattern string, handler http.Handler) {
		registered[pattern] = handler
	})

	for _, pattern := range []string{"GET /api/midi/devices", "GET /api/sessions", "GET /api/midi/lastmessage"} {
		if registered[pattern] == nil {
			t.Errorf("handler %q was not registered", pattern)
		}
	}
}
