// devices_test.go - Tests for Windows audio device handling
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

package audio

import (
	"log/slog"
	"testing"

	"github.com/HomeDing/goding/internal/common"
)

func TestEndpointIdentifiers(t *testing.T) {
	if et, s := ParseEndpoint("out:con"); et != Output || s != "con" {
		t.Fatal("expected out:con to be usable as endpoint identifier")
	}

	if et, s := ParseEndpoint("out.con"); et != Output || s != "con" {
		t.Fatal("expected out:con to be usable as endpoint identifier")
	}

	if et, s := ParseEndpoint("out-con"); et != Output || s != "con" {
		t.Fatal("expected out:con to be usable as endpoint identifier")
	}

	if et, s := ParseEndpoint("out:main"); et != Output || s != "con" {
		t.Fatal("expected out:con to be usable as endpoint identifier")
	}

	if et, s := ParseEndpoint("out:console"); et != Output || s != "con" {
		t.Fatal("expected out:con to be usable as endpoint identifier")
	}
	if et, s := ParseEndpoint("out:communication"); et != Output || s != "com" {
		t.Fatal("expected out:communication to normalize to out:com")
	}
	if et, s := ParseEndpoint("output:multimedia"); et != Output || s != "mul" {
		t.Fatal("expected output:multimedia to normalize to output:mul")
	}

	rolePrefixes := []struct {
		name string
		want string
	}{
		{name: "con", want: "con"},
		{name: "cons", want: "con"},
		{name: "console", want: "con"},
		{name: "com", want: "com"},
		{name: "comm", want: "com"},
		{name: "communication", want: "com"},
		{name: "mul", want: "mul"},
		{name: "mult", want: "mul"},
		{name: "multimedia", want: "mul"},
		{name: "concrete", want: "concrete"},
	}
	for _, test := range rolePrefixes {
		if _, got := ParseEndpoint("out:" + test.name); got != test.want {
			t.Errorf("ParseEndpoint(out:%q) name = %q, want %q", test.name, got, test.want)
		}
	}

	if et, s := ParseEndpoint("in:main"); et != Input || s != "con" {
		t.Fatal("expected out:con to be usable as endpoint identifier")
	}

	if et, s := ParseEndpoint("in:special"); et != Input || s != "special" {
		t.Fatal("expected out:con to be usable as endpoint identifier")
	}

	if et, s := ParseEndpoint("app:edge"); et != Application || s != "edge" {
		t.Fatal("expected out:con to be usable as endpoint identifier")
	}

	if et, s := ParseEndpoint("miss:edge"); et != Unknown || s != "edge" {
		t.Fatal("expected out:con to be usable as endpoint identifier")
	}
} // TestEndpointIdentifiers()

func TestListEndpoints(t *testing.T) {

	// endpoints can hold devices and sessions
	var endpoints []common.Endpoint

	// ===== output devices =====
	devices, _ := ListDevices(Output)
	for i := range devices {
		endpoints = append(endpoints, &devices[i])
	}

	sessions, _ := ListSessions()
	for i := range sessions {
		endpoints = append(endpoints, &sessions[i])
	}

	for _, ep := range endpoints {
		vol, _ := ep.GetVolume()
		slog.Info("TestListEndpoints", "ep", ep, "volume", vol)
	}
}

func TestEndpointVolume(t *testing.T) {

}

func TestEndpointMute(t *testing.T) {

}

// End.
