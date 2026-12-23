// audioServices_test.go - Tests for audio REST services
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

package audio

import (
	"net/http"
	"testing"
)

func TestRegisterAudioHTTPHandlers(t *testing.T) {
	registered := make(map[string]http.Handler)
	RegisterHTTPHandlers(func(pattern string, handler http.Handler) {
		registered[pattern] = handler
	})

	for _, pattern := range []string{
		"GET /api/audio/sessions",
		"GET /api/audio/input",
		"GET /api/audio/output",
	} {
		if registered[pattern] == nil {
			t.Errorf("handler %q was not registered", pattern)
		}
	}
}

// End.
