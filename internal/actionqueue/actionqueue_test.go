// actionqueue_test.go - Tests for the in-memory action queue
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

package actionQueue

import (
	"reflect"
	"testing"
	"time"
)

func TestRemoveActionsForTarget(t *testing.T) {
	actions := []string{
		"output/1?value=10",
		"switch/2?value=1",
		"output/1?value=20",
	}

	got := removeActionsForTarget(actions, "output/1")
	want := []string{"switch/2?value=1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("removeActionsForTarget() = %v, want %v", got, want)
	}
}

func TestSplitActions(t *testing.T) {
	got := splitActions("output/1?value=10, switch/2?value=1,,light/3?value=1")
	want := []string{
		"output/1?value=10",
		"switch/2?value=1",
		"light/3?value=1",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("splitActions() = %v, want %v", got, want)
	}
}

func TestAddOnceRejectsMultipleActions(t *testing.T) {
	mu.Lock()
	queue = nil
	mu.Unlock()

	AddOnce("output/1?value=10, switch/2?value=1")

	mu.Lock()
	defer mu.Unlock()
	if len(queue) != 0 {
		t.Fatalf("AddOnce() queued multiple actions: %v", queue)
	}
}

func TestParseWaitAction(t *testing.T) {
	tests := []struct {
		action  string
		want    time.Duration
		special bool
	}{
		{action: "wait:250ms", want: 250 * time.Millisecond, special: true},
		{action: "w:2s", want: 2 * time.Second, special: true},
		{action: "WAIT:1s", want: 1 * time.Second, special: true},
		{action: "output/1?value=10", want: 0, special: false},
		{action: "wait:not-a-duration", want: -1, special: true},
		{action: "wait:-1s", want: -1, special: true},
	}

	for _, tt := range tests {
		got, special := parseWaitAction(tt.action)
		if special != tt.special {
			t.Errorf("parseWaitAction(%q) special = %v, want %v", tt.action, special, tt.special)
		}
		if got != tt.want {
			t.Errorf("parseWaitAction(%q) duration = %v, want %v", tt.action, got, tt.want)
		}
	}
}

// End.
