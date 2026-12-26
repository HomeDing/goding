// scene.go - Scene preset and sequenced action element
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

// Package elements contains implementations of UI/control elements used by GoDing.
package elements

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	actionQueue "github.com/HomeDing/goding/internal/actionqueue"
	"github.com/HomeDing/goding/internal/common"
	"github.com/HomeDing/goding/internal/global"
)

// Scene emits configured steps and optionally waits between them.
type Scene struct {
	Base
	steps     []string
	delay     time.Duration
	addAction func(string)
}

func init() {
	RegisterFactory("scene", NewSceneFactory)
}

// NewSceneFactory creates a Scene element with its default configuration.
func NewSceneFactory(elementID string) common.Element {
	e := &Scene{
		Base:      *NewBaseFactory("scene", elementID),
		delay:     100 * time.Millisecond,
		addAction: actionQueue.Add,
	}
	e.Config["steps"] = "[]"
	e.Config["delay"] = "100ms"
	return e
}

// Set applies scene configuration or advances the configured sequence.
func (e *Scene) Set(key string, value string) bool {
	slog.Debug("scene.set", "element", e.GetKey(), "key", key, "value", value)

	switch strings.ToLower(key) {
	case "steps":
		if !global.ConfigMode {
			slog.Error("config change rejected after startup", "element", e.GetKey(), "key", "steps", "value", value)
			return true
		}
		var steps []string
		if err := json.Unmarshal([]byte(value), &steps); err != nil {
			slog.Error("invalid scene steps", "element", e.GetKey(), "error", err)
			return true
		}
		e.steps = steps
		e.Config["steps"] = value
		return true

	case "delay":
		if !global.ConfigMode {
			slog.Error("config change rejected after startup", "element", e.GetKey(), "key", "delay", "value", value)
			return true
		}
		delay, err := parseSceneDelay(value)
		if err != nil {
			slog.Error("invalid scene delay", "element", e.GetKey(), "delay", value, "error", err)
			return true
		}
		e.delay = delay
		e.Config["delay"] = value
		return true

	case "start":
		e.startScene()
		return true

	case "stop":
		return false

	default:
		return e.Base.Set(key, value)
	}
}

// parseSceneDelay parses duration syntax or a numeric number of seconds.
func parseSceneDelay(value string) (time.Duration, error) {
	value = strings.TrimSpace(value)
	duration, err := time.ParseDuration(value)
	if err == nil {
		if duration < 0 {
			return 0, fmt.Errorf("duration must not be negative")
		}
		return duration, nil
	}

	seconds, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid duration %q", value)
	}
	duration = time.Duration(seconds * float64(time.Second))
	if duration < 0 {
		return 0, fmt.Errorf("duration must not be negative")
	}
	return duration, nil
}

// startScene starts at the first step and queues automatic progress when configured.
func (e *Scene) startScene() {
	e.Base.Start()
	e.emitSteps()
}

// emitSteps queues the remaining configured steps and optional waits.
func (e *Scene) emitSteps() {
	for index := 0; index < len(e.steps); index++ {
		e.emitStep(index)
		if e.delay > 0 && index+1 < len(e.steps) {
			e.addAction("w:" + e.delay.String())
		}
	}
}

// emitStep queues one scene step.
func (e *Scene) emitStep(index int) {
	steps := len(e.steps)
	if steps == 0 {
		return
	}
	if index >= 0 && index < steps {
		e.addAction(e.steps[index])
	}
}

// Start activates the Scene element.
func (e *Scene) Start() {
	e.Base.Start()
}

// End.
