//go:build windows

// keyboard.go - Keyboard input simulation element implementation
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

// Package elements contains implementations of UI/control elements used by GoDing.
package elements

import (
	"fmt"
	"log/slog"
	"strings"
	"unsafe"

	"github.com/HomeDing/goding/internal/common"
	keyboardandmouse "github.com/deploymenttheory/go-bindings-win32/bindings/win32/ui/input/keyboardandmouse"
)

// Keyboard simulates configured keyboard key sequences.
type Keyboard struct {
	Base
	sendInputs func([]keyboardandmouse.INPUT) error
}

// keyboardSequence contains the keys held in one key combination.
type keyboardSequence struct {
	keys []keyboardandmouse.VIRTUAL_KEY
}

func init() {
	RegisterFactory("keyboard", NewKeyboardFactory)
}

// NewKeyboardFactory creates a Keyboard element with an empty command configuration.
func NewKeyboardFactory(elementID string) common.Element {
	e := &Keyboard{
		Base: *NewBaseFactory("keyboard", elementID),
	}
	e.Config["command"] = ""
	e.sendInputs = sendKeyboardInputs
	return e
}

// parseKeyName converts a key name or single character to a Windows virtual key.
func parseKeyName(name string) (keyboardandmouse.VIRTUAL_KEY, error) {
	normalized := strings.ToLower(strings.TrimSpace(name))

	namedKeys := map[string]keyboardandmouse.VIRTUAL_KEY{
		"back":        keyboardandmouse.VK_BACK,
		"backspace":   keyboardandmouse.VK_BACK,
		"tab":         keyboardandmouse.VK_TAB,
		"clear":       keyboardandmouse.VK_CLEAR,
		"enter":       keyboardandmouse.VK_RETURN,
		"return":      keyboardandmouse.VK_RETURN,
		"shift":       keyboardandmouse.VK_SHIFT,
		"ctrl":        keyboardandmouse.VK_CONTROL,
		"control":     keyboardandmouse.VK_CONTROL,
		"alt":         keyboardandmouse.VK_MENU,
		"menu":        keyboardandmouse.VK_MENU,
		"pause":       keyboardandmouse.VK_PAUSE,
		"capslock":    keyboardandmouse.VK_CAPITAL,
		"escape":      keyboardandmouse.VK_ESCAPE,
		"esc":         keyboardandmouse.VK_ESCAPE,
		"space":       keyboardandmouse.VK_SPACE,
		"pageup":      keyboardandmouse.VK_PRIOR,
		"pgup":        keyboardandmouse.VK_PRIOR,
		"pagedown":    keyboardandmouse.VK_NEXT,
		"pgdn":        keyboardandmouse.VK_NEXT,
		"end":         keyboardandmouse.VK_END,
		"home":        keyboardandmouse.VK_HOME,
		"left":        keyboardandmouse.VK_LEFT,
		"up":          keyboardandmouse.VK_UP,
		"right":       keyboardandmouse.VK_RIGHT,
		"down":        keyboardandmouse.VK_DOWN,
		"select":      keyboardandmouse.VK_SELECT,
		"print":       keyboardandmouse.VK_PRINT,
		"printscreen": keyboardandmouse.VK_SNAPSHOT,
		"snapshot":    keyboardandmouse.VK_SNAPSHOT,
		"insert":      keyboardandmouse.VK_INSERT,
		"ins":         keyboardandmouse.VK_INSERT,
		"delete":      keyboardandmouse.VK_DELETE,
		"del":         keyboardandmouse.VK_DELETE,
		"win":         keyboardandmouse.VK_LWIN,
		"windows":     keyboardandmouse.VK_LWIN,
		"meta":        keyboardandmouse.VK_LWIN,
		"apps":        keyboardandmouse.VK_APPS,
		"contextmenu": keyboardandmouse.VK_APPS,
		"numlock":     keyboardandmouse.VK_NUMLOCK,
		"scrolllock":  keyboardandmouse.VK_SCROLL,
	}
	if vk, ok := namedKeys[normalized]; ok {
		return vk, nil
	}

	if len(normalized) == 1 {
		char := normalized[0]
		if char >= 'a' && char <= 'z' {
			return keyboardandmouse.VIRTUAL_KEY(char - 'a' + 'A'), nil
		}
		if char >= '0' && char <= '9' {
			return keyboardandmouse.VIRTUAL_KEY(char), nil
		}

		punctuationKeys := map[byte]keyboardandmouse.VIRTUAL_KEY{
			' ':  ' ',
			'-':  keyboardandmouse.VK_OEM_MINUS,
			'=':  keyboardandmouse.VK_OEM_PLUS,
			'[':  keyboardandmouse.VK_OEM_4,
			']':  keyboardandmouse.VK_OEM_6,
			'\\': keyboardandmouse.VK_OEM_5,
			';':  keyboardandmouse.VK_OEM_1,
			'\'': keyboardandmouse.VK_OEM_7,
			',':  keyboardandmouse.VK_OEM_COMMA,
			'.':  keyboardandmouse.VK_OEM_PERIOD,
			'/':  keyboardandmouse.VK_OEM_2,
			'`':  keyboardandmouse.VK_OEM_3,
		}
		if vk, ok := punctuationKeys[char]; ok {
			return vk, nil
		}
	}

	if strings.HasPrefix(normalized, "f") {
		var functionNumber int
		if _, err := fmt.Sscanf(normalized, "f%d", &functionNumber); err == nil &&
			functionNumber >= 1 && functionNumber <= 24 {
			return keyboardandmouse.VK_F1 + keyboardandmouse.VIRTUAL_KEY(functionNumber-1), nil
		}
	}

	return 0, fmt.Errorf("unsupported key %q", name)
}

// parseKeyboardCommand parses comma-separated sequences of plus-separated key names.
func parseKeyboardCommand(command string) ([]keyboardSequence, error) {
	sequences := make([]keyboardSequence, 0)
	for _, sequenceText := range strings.Split(command, ",") {
		sequenceText = strings.TrimSpace(sequenceText)
		if sequenceText == "" {
			continue
		}

		keys := make([]keyboardandmouse.VIRTUAL_KEY, 0)
		for _, keyText := range strings.Split(sequenceText, "+") {
			vk, err := parseKeyName(keyText)
			if err != nil {
				return nil, err
			}
			keys = append(keys, vk)
		}
		sequences = append(sequences, keyboardSequence{keys: keys})
	}
	if len(sequences) == 0 {
		return nil, fmt.Errorf("keyboard command is empty")
	}
	return sequences, nil
}

// makeKeyboardInput creates one key-down or key-up Windows input event.
func makeKeyboardInput(vk keyboardandmouse.VIRTUAL_KEY, keyUp bool) keyboardandmouse.INPUT {
	keybdInput := keyboardandmouse.KEYBDINPUT{
		WVk: vk,
	}
	if keyUp {
		keybdInput.DwFlags = keyboardandmouse.KEYEVENTF_KEYUP
	}

	input := keyboardandmouse.INPUT{
		Type: keyboardandmouse.INPUT_KEYBOARD,
	}
	*(*keyboardandmouse.KEYBDINPUT)(unsafe.Pointer(&input.Anonymous)) = keybdInput
	return input
}

// sendKeyboardInputs submits one complete sequence to the Windows input subsystem.
func sendKeyboardInputs(inputs []keyboardandmouse.INPUT) error {
	if len(inputs) == 0 {
		return nil
	}

	sent, err := keyboardandmouse.SendInput(
		inputs,
		int32(unsafe.Sizeof(keyboardandmouse.INPUT{})),
	)
	if err != nil {
		return err
	}
	if int(sent) != len(inputs) {
		return fmt.Errorf("SendInput submitted %d of %d keyboard events", sent, len(inputs))
	}
	return nil
}

// typeKeyboardCommand parses and simulates a keyboard command in sequence.
func (e *Keyboard) typeKeyboardCommand(command string) error {
	sequences, err := parseKeyboardCommand(command)
	if err != nil {
		return err
	}

	inputs := make([]keyboardandmouse.INPUT, 0)
	for _, sequence := range sequences {
		modifiers := make([]keyboardandmouse.VIRTUAL_KEY, 0)
		regularKeys := make([]keyboardandmouse.VIRTUAL_KEY, 0)
		for _, vk := range sequence.keys {
			switch vk {
			case keyboardandmouse.VK_SHIFT,
				keyboardandmouse.VK_CONTROL,
				keyboardandmouse.VK_MENU,
				keyboardandmouse.VK_LWIN:
				modifiers = append(modifiers, vk)
			default:
				regularKeys = append(regularKeys, vk)
			}
		}

		for _, vk := range modifiers {
			inputs = append(inputs, makeKeyboardInput(vk, false))
		}
		for _, vk := range regularKeys {
			inputs = append(inputs, makeKeyboardInput(vk, false))
			inputs = append(inputs, makeKeyboardInput(vk, true))
		}
		for i := len(modifiers) - 1; i >= 0; i-- {
			inputs = append(inputs, makeKeyboardInput(modifiers[i], true))
		}
	}
	return e.sendInputs(inputs)
}

// Set applies keyboard configuration and simulates command sequences for type actions.
func (e *Keyboard) Set(key, value string) bool {
	slog.Debug("keyboard.set", "element", e.GetKey(), "key", key, "value", value)

	switch key {
	case "type":
		command := e.Config["command"]
		if command == "" {
			slog.Warn("keyboard command is empty", "element", e.GetKey())
			return true
		}
		if err := e.typeKeyboardCommand(command); err != nil {
			slog.Error("keyboard command failed", "element", e.GetKey(), "command", command, "error", err)
		}
		return true

	default:
		return e.Base.Set(key, value)
	}
}

// Start activates the Keyboard element.
func (e *Keyboard) Start() {
	slog.Debug("keyboard.start", "element", e.GetKey())
	e.Base.Start()
}

// Stop deactivates the Keyboard element.
func (e *Keyboard) Stop() {
	slog.Debug("keyboard.stop", "element", e.GetKey())
	e.Base.Stop()
}

// End.
