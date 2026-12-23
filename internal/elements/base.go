// base.go - Shared base implementation for element types
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

package elements

import (
	"log/slog"
	"strconv"
	"strings"

	"github.com/HomeDing/goding/internal/global"
)

// MakeKey generates a unique key for an element based on its type and ID.
func MakeKey(t string, id string) string {
	return strings.ToLower(t + "/" + id)
}

// Base provides the common behaviors shared by element implementations.
type Base struct {
	// Type of the element, e.g., "Volume", "Temp", etc. will never be changed after creation.
	elementType string

	// ID of the element, e.g., "main", "0", etc. will never be changed after creation.
	elementID string

	// activated state
	isActive bool

	// Config holds the configuration values for the element, which can be set and retrieved.
	Config map[string]string

	// Values holds the current state values of the element, which can be set and retrieved.
	Values map[string]string
}

// NewBaseFactory creates a new Base element for use by element factory functions.
func NewBaseFactory(elType string, elId string) *Base {
	this := &Base{
		elementType: elType,
		elementID:   elId,
		isActive:    false,
		Config:      map[string]string{},
		Values:      map[string]string{},
	}
	this.Config["key"] = MakeKey(elType, elId)
	this.Values["active"] = "0"
	return this
}

// parseBool converts supported textual and numeric boolean values to bool.
// should never returns an error, returns `false` instead.
func parseBool(value string) bool {
	if value == "1" {
		return true
	}
	if value == "0" {
		return false
	}

	normalized := strings.ToLower(strings.TrimSpace(value))
	switch normalized {
	case "true", "yes", "on":
		return true
	case "false", "no", "off":
		return false
	}

	numeric, err := strconv.ParseFloat(normalized, 64)
	return err == nil && numeric > 0
}

func (e *Base) GetKey() string {
	return MakeKey(e.elementType, e.elementID)
}

func (e *Base) IsActive() bool {
	return e.isActive
}

func (e *Base) Get(key string) string {
	if value, ok := e.Config[key]; ok {
		return value
	}
	if value, ok := e.Values[key]; ok {
		return value
	}
	return ""
}

// Set stores a configuration or value for a known key.
// Returns true when the key exists, even if the stored value is unchanged.
// This function will only change known configuration or value keys. Unknown keys will be ignored and return false.
// The keys are case-sensitive and must be passed as lowercase.
func (e *Base) Set(key, value string) bool {
	switch key {
	case "start":
		e.Start()
		return true

	case "stop":
		e.Stop()
		return true
	}

	if oldValue, ok := e.Config[key]; ok {
		if !global.ConfigMode {
			slog.Error("config change rejected after startup", "element", e.GetKey(), "key", key, "value", value)
			return true
		}

		if value != oldValue {
			e.Config[key] = value
		}
		return true
	}

	if oldValue, ok := e.Values[key]; ok {
		if value != oldValue {
			e.Values[key] = value
		}
		return true
	}
	return false
} // Set()

// SetBool stores a boolean configuration or runtime value as "0" or "1".
func (e *Base) SetBool(key string, value bool) bool {
	if value {
		return e.Set(key, "1")
	}
	return e.Set(key, "0")
}

func (e *Base) Start() {
	slog.Debug("base.start", "element", e.GetKey())
	// Base element does not have any specific start behavior.
	e.Values["active"] = "1"
	e.isActive = true
}

func (e *Base) Stop() {
	slog.Debug("base.stop", "element", e.GetKey())
	e.Values["active"] = "0"
	e.isActive = false
}

func (e *Base) Loop() bool {
	return false
}

func (e *Base) State() map[string]string {
	return e.Values
}

// End.
