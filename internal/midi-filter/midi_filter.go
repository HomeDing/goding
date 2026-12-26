// midi_filter.go - MIDI message filter parsing and action registration
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

// Package midifilter parses MIDI message filters and registered actions.
package midifilter

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

const (
	DefaultMin = 0
	DefaultMax = 127
)

// Filter identifies a MIDI message and an inclusive value range.
type Filter struct {
	Message string
	Min     uint8
	Max     uint8
}

// Entry associates a MIDI filter with the action it dispatches.
type Entry struct {
	Filter Filter
	Action string
}

// Registry stores MIDI action registrations in registration order.
type Registry struct {
	mu      sync.RWMutex
	entries []Entry
}

var actionsRegistry Registry

// Register adds or replaces an action in the package-level MIDI registry.
func Register(text string, action string) error {
	return actionsRegistry.Register(text, action)
}

// Find returns the action for a MIDI message in the package-level MIDI registry.
func Find(message string, value uint8) (string, bool) {
	return actionsRegistry.Find(message, value)
}

// Normalize removes whitespace and lowercases a MIDI message string.
func Normalize(message string) string {
	message = strings.ToLower(message)
	message = strings.Join(strings.Fields(message), "")
	return message
}

// Parse parses a MIDI message filter with an optional inclusive value range.
// Supported syntax is `[channel]CCcontroller,min-max`.
func Parse(text string) (Filter, error) {
	messageText, rangeText, hasRange := strings.Cut(strings.TrimSpace(text), ",")
	messageText = Normalize(messageText)
	if messageText == "" {
		return Filter{}, fmt.Errorf("MIDI message is empty")
	}

	filter := Filter{
		Message: messageText,
		Min:     DefaultMin,
		Max:     DefaultMax,
	}
	if !hasRange {
		return filter, nil
	}

	rangeText = strings.TrimSpace(rangeText)
	if strings.Count(rangeText, "-") != 1 {
		return Filter{}, fmt.Errorf("invalid MIDI value range %q", rangeText)
	}
	minText, maxText, _ := strings.Cut(rangeText, "-")
	minText = strings.TrimSpace(minText)
	maxText = strings.TrimSpace(maxText)
	if minText == "" && maxText == "" {
		return Filter{}, fmt.Errorf("invalid MIDI value range %q", rangeText)
	}

	if minText != "" {
		value, err := parseValue(minText)
		if err != nil {
			return Filter{}, fmt.Errorf("invalid MIDI minimum %q: %w", minText, err)
		}
		filter.Min = value
	}
	if maxText != "" {
		value, err := parseValue(maxText)
		if err != nil {
			return Filter{}, fmt.Errorf("invalid MIDI maximum %q: %w", maxText, err)
		}
		filter.Max = value
	}
	if filter.Min > filter.Max {
		return Filter{}, fmt.Errorf("MIDI minimum %d exceeds maximum %d", filter.Min, filter.Max)
	}
	return filter, nil
}

func parseValue(text string) (uint8, error) {
	value, err := strconv.ParseUint(text, 10, 8)
	if err != nil {
		return 0, err
	}
	if value > DefaultMax {
		return 0, fmt.Errorf("value must be between 0 and %d", DefaultMax)
	}
	return uint8(value), nil
}

// Matches reports whether a normalized MIDI message and value match the filter.
func (filter Filter) Matches(message string, value uint8) bool {
	return Normalize(message) == filter.Message && value >= filter.Min && value <= filter.Max
}

// Register adds or replaces an action for the exact MIDI filter.
func (registry *Registry) Register(text string, action string) error {
	filter, err := Parse(text)
	if err != nil {
		return err
	}

	registry.mu.Lock()
	defer registry.mu.Unlock()
	for index, entry := range registry.entries {
		if entry.Filter == filter {
			registry.entries[index].Action = action
			return nil
		}
	}
	registry.entries = append(registry.entries, Entry{Filter: filter, Action: action})
	return nil
}

// Find returns the action for the first matching MIDI filter.
func (registry *Registry) Find(message string, value uint8) (string, bool) {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	for _, entry := range registry.entries {
		if entry.Filter.Matches(message, value) {
			return entry.Action, entry.Action != ""
		}
	}
	return "", false
}

// Entries returns a copy of the registered filters and actions.
func (registry *Registry) Entries() []Entry {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	return append([]Entry(nil), registry.entries...)
}

// End.
