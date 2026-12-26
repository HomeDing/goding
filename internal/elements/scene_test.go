// scene_test.go - Tests for the Scene preset element
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

package elements

import (
	"reflect"
	"testing"
	"time"

	"github.com/HomeDing/goding/internal/global"
)

func TestSceneSetStepsAndStart(t *testing.T) {
	previousConfigMode := global.ConfigMode
	global.ConfigMode = true
	defer func() { global.ConfigMode = previousConfigMode }()

	scene := NewSceneFactory("day").(*Scene)
	if !scene.Set("steps", `["light/ceiling?brightness=$v","light/wall?brightness=0"]`) {
		t.Fatal("expected steps configuration to be recognized")
	}
	if !scene.Set("delay", "250ms") {
		t.Fatal("expected delay configuration to be recognized")
	}
	var queued []string
	scene.addAction = func(action string) {
		queued = append(queued, action)
	}
	scene.Set("start", "1")

	want := []string{
		"light/ceiling?brightness=$v",
		"w:250ms",
		"light/wall?brightness=0",
	}
	if !reflect.DeepEqual(queued, want) {
		t.Fatalf("queued actions = %v, want %v", queued, want)
	}
}

func TestParseSceneDelay(t *testing.T) {
	duration, err := parseSceneDelay("2s")
	if err != nil {
		t.Fatalf("parseSceneDelay returned error: %v", err)
	}
	if duration != 2*time.Second {
		t.Fatalf("parseSceneDelay = %v, want %v", duration, 2*time.Second)
	}

	duration, err = parseSceneDelay("1")
	if err != nil {
		t.Fatalf("numeric parseSceneDelay returned error: %v", err)
	}
	if duration != time.Second {
		t.Fatalf("numeric parseSceneDelay = %v, want %v", duration, time.Second)
	}

	if _, err := parseSceneDelay("-1s"); err == nil {
		t.Fatal("expected negative duration to be rejected")
	}
}

func TestSceneRejectsRemovedActions(t *testing.T) {
	scene := NewSceneFactory("presets").(*Scene)
	for _, key := range []string{"next", "prev", "value", "stop"} {
		if scene.Set(key, "1") {
			t.Errorf("scene.Set(%q) = true, want false", key)
		}
	}
}

// End.
