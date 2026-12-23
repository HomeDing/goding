// session_test.go - Tests for the Windows application audio session element
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

package elements

import (
	"testing"

	"github.com/HomeDing/goding/internal/audio"
)

func TestNewSessionFactory(t *testing.T) {
	session := NewSessionFactory("edge").(*Session)

	if got, want := session.GetKey(), "session/edge"; got != want {
		t.Fatalf("GetKey() = %q, want %q", got, want)
	}
	if got := session.Config["name"]; got != "" {
		t.Fatalf("name = %q, want empty", got)
	}
	if got := session.Config["osd"]; got != "1" {
		t.Fatalf("osd = %q, want 1", got)
	}
	if got := session.Values["volume"]; got != "50" {
		t.Fatalf("volume = %q, want 50", got)
	}
	if got := session.Values["mute"]; got != "0" {
		t.Fatalf("mute = %q, want 0", got)
	}
	if _, exists := session.Values["value"]; exists {
		t.Fatal("value should not be stored as a Session runtime value")
	}
	if session.Loop() {
		t.Fatal("Loop() = true, want false")
	}
}

func TestSessionSetValueAlias(t *testing.T) {
	session := NewSessionFactory("edge").(*Session)

	if !session.Set("value", "74") {
		t.Fatal("expected value alias to be accepted")
	}
	if got := session.Values["volume"]; got != "74" {
		t.Fatalf("volume = %q, want 74", got)
	}
	if _, exists := session.Values["value"]; exists {
		t.Fatal("value should not be stored as a Session runtime value")
	}

	if !session.Set("volume", "125") {
		t.Fatal("expected volume to be accepted and clamped")
	}
	if got := session.Values["volume"]; got != "100" {
		t.Fatalf("volume = %q, want 100", got)
	}
	if session.Set("volume", "invalid") {
		t.Fatal("expected invalid numeric volume to be rejected")
	}
	if session.Set("socks", "on") {
		t.Fatal("expected unknown key to be rejected")
	}
}

func TestSessionTracksConfiguredStartupState(t *testing.T) {
	session := NewSessionFactory("edge").(*Session)
	if session.volumeConfigured || session.muteConfigured {
		t.Fatal("new Session should not treat defaults as configured startup values")
	}
	if !session.Set("volume", "74") {
		t.Fatal("expected volume to be accepted")
	}
	if !session.Set("mute", "1") {
		t.Fatal("expected mute to be accepted")
	}
	if !session.volumeConfigured || !session.muteConfigured {
		t.Fatal("explicit volume/mute settings should be tracked")
	}
}

func TestSessionSetMute(t *testing.T) {
	session := NewSessionFactory("edge").(*Session)

	if !session.Set("mute", "YES") {
		t.Fatal("expected yes to be accepted")
	}
	if got := session.Values["mute"]; got != "1" {
		t.Fatalf("mute = %q, want 1", got)
	}

	if !session.Set("mute", "off") {
		t.Fatal("expected off to be accepted")
	}
	if got := session.Values["mute"]; got != "0" {
		t.Fatalf("mute = %q, want 0", got)
	}
}

func TestSessionSetNameAndResolveSession(t *testing.T) {
	session := NewSessionFactory("edge").(*Session)
	lookedUpName := ""
	session.findSession = func(name string) *audio.SessionInfo {
		lookedUpName = name
		return &audio.SessionInfo{}
	}

	if !session.Set("name", "  Microsoft Edge  ") {
		t.Fatal("expected name to be accepted")
	}
	if got := session.Config["name"]; got != "microsoft edge" {
		t.Fatalf("name = %q, want microsoft edge", got)
	}

	session.Start()
	session.Start()
	if lookedUpName == "" {
		t.Fatal("expected session lookup to run while started")
	}
}

// End.
