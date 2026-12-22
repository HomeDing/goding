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
	"slices"
	"strings"
	"unicode"
	"unicode/utf16"
	"unsafe"

	"github.com/HomeDing/goding/internal/common"
	key "github.com/deploymenttheory/go-bindings-win32/bindings/win32/ui/input/keyboardandmouse"
)

// Keyboard simulates configured keyboard key sequences.
type Keyboard struct {
	Base
	sendInputs func([]key.INPUT) error
}

// keyboardSequence contains the keys held in one key combination.
type keyboardSequence struct {
	keys []key.VIRTUAL_KEY
	text string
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
func parseKeyName(name string) (key.VIRTUAL_KEY, error) {
	normalized := strings.ToLower(strings.TrimSpace(name))

	namedKeys := map[string]key.VIRTUAL_KEY{
		"back":        key.VK_BACK,
		"tab":         key.VK_TAB,
		"clear":       key.VK_CLEAR,
		"enter":       key.VK_RETURN,
		"return":      key.VK_RETURN,
		"shift":       key.VK_SHIFT,
		"ctrl":        key.VK_CONTROL,
		"alt":         key.VK_MENU,
		"escape":      key.VK_ESCAPE,
		"home":        key.VK_HOME,
		"print":       key.VK_PRINT,
		"printscreen": key.VK_SNAPSHOT,
		"snapshot":    key.VK_SNAPSHOT,
		"win":         key.VK_LWIN,
		"windows":     key.VK_LWIN,
	}
	if vk, ok := namedKeys[normalized]; ok {
		return vk, nil
	}

	if len(normalized) == 1 {
		char := normalized[0]
		if char >= 'a' && char <= 'z' {
			return key.VIRTUAL_KEY(char - 'a' + 'A'), nil
		}
		if char >= '0' && char <= '9' {
			return key.VIRTUAL_KEY(char), nil
		}

		punctuationKeys := map[byte]key.VIRTUAL_KEY{
			' ':  ' ',
			'-':  key.VK_OEM_MINUS,
			'=':  key.VK_OEM_PLUS,
			'[':  key.VK_OEM_4,
			']':  key.VK_OEM_6,
			'\\': key.VK_OEM_5,
			';':  key.VK_OEM_1,
			'\'': key.VK_OEM_7,
			',':  key.VK_OEM_COMMA,
			'.':  key.VK_OEM_PERIOD,
			'/':  key.VK_OEM_2,
			'`':  key.VK_OEM_3,
		}
		if vk, ok := punctuationKeys[char]; ok {
			return vk, nil
		}
	}

	return 0, fmt.Errorf("unsupported key %q", name)
}

// parseKeyboardCommand parses regular text and brace-delimited key sequences.
func parseKeyboardCommand(command string) ([]keyboardSequence, error) {
	sequences := make([]keyboardSequence, 0)
	text := make([]rune, 0)
	runes := []rune(command)

	flushText := func() error {
		if len(text) == 0 {
			return nil
		}
		textValue := strings.TrimSpace(string(text))
		if textValue != "" && strings.Contains(textValue, "+") {
			keys := make([]key.VIRTUAL_KEY, 0)
			for keyText := range strings.SplitSeq(textValue, "+") {
				vk, err := parseKeyName(keyText)
				if err != nil {
					return err
				}
				keys = append(keys, vk)
			}
			sequences = append(sequences, keyboardSequence{keys: keys})
			text = text[:0]
			return nil
		}
		sequences = append(sequences, keyboardSequence{text: string(text)})
		text = text[:0]
		return nil
	}

	for index := 0; index < len(runes); index++ {
		r := runes[index]
		switch r {
		case '\\':
			if index+1 < len(runes) {
				index++
				text = append(text, runes[index])
			} else {
				text = append(text, r)
			}

		case ',':
			if err := flushText(); err != nil {
				return nil, err
			}

		case '{':
			if err := flushText(); err != nil {
				return nil, err
			}
			end := index + 1
			escaped := false
			for end < len(runes) {
				if runes[end] == '\\' && !escaped {
					escaped = true
					end++
					continue
				}
				if runes[end] == '}' && !escaped {
					break
				}
				escaped = false
				end++
			}
			if end >= len(runes) {
				return nil, fmt.Errorf("unterminated key sequence")
			}

			sequenceText := string(runes[index+1 : end])
			sequenceText = strings.ReplaceAll(sequenceText, `\,`, `,`)
			parts := strings.FieldsFunc(sequenceText, func(r rune) bool {
				return r == ',' || unicode.IsSpace(r)
			})
			if len(parts) == 0 {
				return nil, fmt.Errorf("key sequence is empty")
			}
			for _, part := range parts {
				part = strings.TrimSpace(part)
				part = strings.ReplaceAll(part, "-", "+")
				keys := make([]key.VIRTUAL_KEY, 0)
				for keyText := range strings.SplitSeq(part, "+") {
					vk, err := parseKeyName(keyText)
					if err != nil {
						return nil, err
					}
					keys = append(keys, vk)
				}
				sequences = append(sequences, keyboardSequence{keys: keys})
			}
			index = end

		default:
			text = append(text, r)
		}
	}
	if err := flushText(); err != nil {
		return nil, err
	}

	if len(sequences) == 0 {
		return nil, fmt.Errorf("keyboard command is empty")
	}
	return sequences, nil
}

// makeKeyboardInput creates one key-down or key-up Windows input event.
func makeKeyboardInput(vk key.VIRTUAL_KEY, keyUp bool) key.INPUT {
	keybdInput := key.KEYBDINPUT{
		WVk: vk,
	}
	if keyUp {
		keybdInput.DwFlags = key.KEYEVENTF_KEYUP
	}

	input := key.INPUT{
		Type: key.INPUT_KEYBOARD,
	}
	*(*key.KEYBDINPUT)(unsafe.Pointer(&input.Anonymous)) = keybdInput
	return input
}

// makeUnicodeInput creates an input event for one UTF-16 character.
func makeUnicodeInput(char uint16, keyUp bool) key.INPUT {
	keybdInput := key.KEYBDINPUT{
		WScan:   char,
		DwFlags: key.KEYEVENTF_UNICODE,
	}
	if keyUp {
		keybdInput.DwFlags |= key.KEYEVENTF_KEYUP
	}

	input := key.INPUT{
		Type: key.INPUT_KEYBOARD,
	}
	*(*key.KEYBDINPUT)(unsafe.Pointer(&input.Anonymous)) = keybdInput
	return input
}

// sendKeyboardInputs submits one complete sequence to the Windows input subsystem.
func sendKeyboardInputs(inputs []key.INPUT) error {
	if len(inputs) == 0 {
		return nil
	}

	sent, err := key.SendInput(
		inputs,
		int32(unsafe.Sizeof(key.INPUT{})),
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

	inputs := make([]key.INPUT, 0)
	for _, sequence := range sequences {
		if sequence.text != "" {
			for _, r := range sequence.text {
				vk, ascii, shift := 0, false, false
				switch {
				case r >= 'a' && r <= 'z':
					vk = int(key.VIRTUAL_KEY(r - 'a' + 'A'))
					ascii = true
				case r >= 'A' && r <= 'Z':
					vk = int(key.VIRTUAL_KEY(r - 'A' + 'A'))
					ascii, shift = true, true
				case r >= '0' && r <= '9':
					vk = int(key.VIRTUAL_KEY(r))
					ascii = true
				case r == ' ':
					vk = int(key.VK_SPACE)
					ascii = true
				case r == '\n':
					vk = int(key.VK_RETURN)
					ascii = true
				default:
					punctuationKeys := map[rune]struct {
						vk    key.VIRTUAL_KEY
						shift bool
					}{
						'-':  {key.VK_OEM_MINUS, false},
						'_':  {key.VK_OEM_MINUS, true},
						'=':  {key.VK_OEM_PLUS, false},
						'+':  {key.VK_OEM_PLUS, true},
						'[':  {key.VK_OEM_4, false},
						'{':  {key.VK_OEM_4, true},
						']':  {key.VK_OEM_6, false},
						'}':  {key.VK_OEM_6, true},
						'\\': {key.VK_OEM_5, false},
						'|':  {key.VK_OEM_5, true},
						';':  {key.VK_OEM_1, false},
						':':  {key.VK_OEM_1, true},
						'\'': {key.VK_OEM_7, false},
						'"':  {key.VK_OEM_7, true},
						',':  {key.VK_OEM_COMMA, false},
						'<':  {key.VK_OEM_COMMA, true},
						'.':  {key.VK_OEM_PERIOD, false},
						'>':  {key.VK_OEM_PERIOD, true},
						'/':  {key.VK_OEM_2, false},
						'?':  {key.VK_OEM_2, true},
						'`':  {key.VK_OEM_3, false},
						'~':  {key.VK_OEM_3, true},
						'!':  {key.VK_1, true},
						'@':  {key.VK_2, true},
						'#':  {key.VK_3, true},
						'$':  {key.VK_4, true},
						'%':  {key.VK_5, true},
						'^':  {key.VK_6, true},
						'&':  {key.VK_7, true},
						'*':  {key.VK_8, true},
						'(':  {key.VK_9, true},
						')':  {key.VK_0, true},
					}
					if punctuation, ok := punctuationKeys[r]; ok {
						vk = int(punctuation.vk)
						ascii, shift = true, punctuation.shift
					}
				}

				if ascii {
					if shift {
						inputs = append(inputs, makeKeyboardInput(key.VK_SHIFT, false))
					}
					vkey := key.VIRTUAL_KEY(vk)
					inputs = append(inputs, makeKeyboardInput(vkey, false))
					inputs = append(inputs, makeKeyboardInput(vkey, true))
					if shift {
						inputs = append(inputs, makeKeyboardInput(key.VK_SHIFT, true))
					}
					continue
				}

				for _, char := range utf16.Encode([]rune{r}) {
					inputs = append(inputs, makeUnicodeInput(char, false))
					inputs = append(inputs, makeUnicodeInput(char, true))
				}
			}
			continue
		}

		modifiers := make([]key.VIRTUAL_KEY, 0)
		regularKeys := make([]key.VIRTUAL_KEY, 0)
		for _, vk := range sequence.keys {
			switch vk {
			case key.VK_SHIFT,
				key.VK_CONTROL,
				key.VK_MENU,
				key.VK_LWIN:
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
		for _, modifier := range slices.Backward(modifiers) {
			inputs = append(inputs, makeKeyboardInput(modifier, true))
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
