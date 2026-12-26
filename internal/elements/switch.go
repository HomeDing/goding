// switch.go - Boolean switch element implementation
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

// Package elements contains implementations of UI/control elements used by GoDing.
package elements

import (
	"log/slog"
	"strconv"
	"strings"

	actionQueue "github.com/HomeDing/goding/internal/actionqueue"
	"github.com/HomeDing/goding/internal/common"
	"github.com/HomeDing/goding/internal/global"
)

// Switch provides a boolean runtime value and emits configured actions on changes.
type Switch struct {
	Base
	addAction func(string)
}

func init() {
	RegisterFactory("switch", NewSwitchFactory)
}

// NewSwitchFactory creates a Switch element with a low initial value.
func NewSwitchFactory(elementID string) common.Element {
	e := &Switch{
		Base:      *NewBaseFactory("switch", elementID),
		addAction: actionQueue.Add,
	}
	e.Config["value"] = "0"
	e.Config["onvalue"] = ""
	e.Config["onhigh"] = ""
	e.Config["onlow"] = ""
	e.Config["label"] = ""
	e.Values["value"] = "0"
	return e
}

// Get returns the runtime switch value for the value key.
func (e *Switch) Get(key string) string {
	if strings.ToLower(key) == "value" {
		return e.Values["value"]
	}
	return e.Base.Get(key)
}

// Set initializes or changes the switch value and emits configured outbound actions.
func (e *Switch) Set(key string, value string) bool {
	slog.Debug("switch.set", "element", e.GetKey(), "key", key, "value", value)
	key = strings.ToLower(key)

	switch key {
	case "value":
		next := switchValue(value)
		if global.ConfigMode {
			e.Config["value"] = next
			e.Values["value"] = next
			return true
		}
		e.setValue(next)
		return true

	case "toggle":
		if parseBool(value) {
			if e.Values["value"] == "1" {
				e.setValue("0")
			} else {
				e.setValue("1")
			}
		}
		return true

	case "onvalue", "onhigh", "onlow", "label":
		if global.ConfigMode {
			e.Config[key] = value
			return true
		}
		slog.Error("config change rejected after startup", "element", e.GetKey(), "key", key, "value", value)
		return true

	default:
		return e.Base.Set(key, value)
	}
}

// switchValue converts only logical zero values to "0"; all other values become "1".
func switchValue(value string) string {
	normalized := strings.ToLower(strings.TrimSpace(value))
	switch normalized {
	case "", "0", "0.0", "false", "no", "off":
		return "0"
	}
	if number, err := strconv.ParseFloat(normalized, 64); err == nil {
		if number == 0 {
			return "0"
		}
	}
	return "1"
}

// setValue changes the runtime value and queues outbound actions only on changes.
func (e *Switch) setValue(next string) {
	previous := e.Values["value"]
	e.Values["value"] = next
	if previous == next {
		return
	}

	e.emitEvent("onvalue", next)
	if next == "1" {
		e.emitEvent("onhigh", "1")
	} else {
		e.emitEvent("onlow", "0")
	}
}

// emitEvent queues a configured event action and substitutes $v.
func (e *Switch) emitEvent(key string, value string) {
	action := e.Config[key]
	if action == "" {
		return
	}
	action = strings.ReplaceAll(action, "$v", value)
	action = strings.ReplaceAll(action, "$value", value)
	e.addAction(action)
}

// Start activates the Switch element.
func (e *Switch) Start() {
	slog.Debug("switch.start", "element", e.GetKey())
	e.Base.Start()
}

// State returns the switch runtime state.
func (e *Switch) State() map[string]string {
	state := e.Base.State()
	state["value"] = e.Values["value"]
	return state
}

// End.
