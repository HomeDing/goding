// devices_test.go - Tests for Windows audio device handling
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

package audio

import (
	"testing"
)

func TestListSessions(t *testing.T) {
	var sessions []SessionInfo
	var err error

	sessions, err = ListSessions()
	if err != nil {
		t.Skipf("Audio session enumeration unavailable: %v", err)
	}

	for index, session := range sessions {
		if session.Name == "" {
			t.Errorf("device %d has an empty friendly name", index)
		}
	}

}

func TestFindSession(t *testing.T) {
	if s := FindSession("System sounds"); s == nil {
		t.Log("'System sounds' audio session could not be found.")
	}
	if s := FindSession("Edge"); s == nil {
		t.Log("'Edge' audio session could not be found.")
	}

	if s := FindSession("Traydio"); s == nil {
		t.Log("'Traydio' audio session could not be found.")
	}
}

func TestSessionSystemSoundClassification(t *testing.T) {
	tests := []struct {
		pid  uint32
		want bool
	}{
		{pid: 0, want: true},
		{pid: 4192, want: false},
	}

	for _, test := range tests {
		got := isSystemSoundSession(test.pid)
		if got != test.want {
			t.Errorf("system sound classification for PID %d = %v, want %v", test.pid, got, test.want)
		}
	}
}

func TestSessionVolume(t *testing.T) {
	if s := FindSession("Edge"); s == nil {
		t.Log("'Edge' audio session could not be found.")
	} else {
		vol, _ := s.GetVolume()
		t.Log("'Edge' volume", vol)

		s.SetVolume(vol + 10)
		s.SetVolume(vol)
	}

}

// End.
