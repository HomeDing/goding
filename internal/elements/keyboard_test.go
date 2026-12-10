//go:build windows

// keyboard_test.go - Tests for the Keyboard element implementation
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

package elements

import (
	"testing"

	keyboardandmouse "github.com/deploymenttheory/go-bindings-win32/bindings/win32/ui/input/keyboardandmouse"
)

func TestParseKeyboardCommand(t *testing.T) {
	sequences, err := parseKeyboardCommand("Ctrl+C, Alt+Tab, Win+H")
	if err != nil {
		t.Fatalf("parseKeyboardCommand returned error: %v", err)
	}
	if len(sequences) != 3 {
		t.Fatalf("expected 3 sequences, got %d", len(sequences))
	}

	if len(sequences[0].keys) != 2 ||
		sequences[0].keys[0] != keyboardandmouse.VK_CONTROL ||
		sequences[0].keys[1] != keyboardandmouse.VK_C {
		t.Fatalf("unexpected first sequence: %v", sequences[0].keys)
	}
	if len(sequences[1].keys) != 2 ||
		sequences[1].keys[0] != keyboardandmouse.VK_MENU ||
		sequences[1].keys[1] != keyboardandmouse.VK_TAB {
		t.Fatalf("unexpected second sequence: %v", sequences[1].keys)
	}
	if len(sequences[2].keys) != 2 ||
		sequences[2].keys[0] != keyboardandmouse.VK_LWIN ||
		sequences[2].keys[1] != keyboardandmouse.VK_H {
		t.Fatalf("unexpected third sequence: %v", sequences[2].keys)
	}
}

func TestKeyboardSetTypeUsesConfiguredCommand(t *testing.T) {
	keyboard := NewKeyboardFactory("voice").(*Keyboard)
	if !keyboard.Set("command", "Ctrl+C, Alt+Tab") {
		t.Fatal("expected command configuration to be recognized")
	}

	var submitted int
	keyboard.sendInputs = func(inputs []keyboardandmouse.INPUT) error {
		submitted = len(inputs)
		return nil
	}

	if !keyboard.Set("type", "1") {
		t.Fatal("expected type action to be recognized")
	}
	if submitted == 0 {
		t.Fatal("expected configured key sequence to be submitted")
	}
}

func TestParseKeyboardCommandRejectsUnknownKey(t *testing.T) {
	if _, err := parseKeyboardCommand("Ctrl+NotAKey"); err == nil {
		t.Fatal("expected unknown key to return an error")
	}
}

func TestParseKeyboardCommandBraceSequences(t *testing.T) {
	sequences, err := parseKeyboardCommand("{Ctrl+C}{Alt+Tab}{ENTER}")
	if err != nil {
		t.Fatalf("parseKeyboardCommand returned error: %v", err)
	}
	if len(sequences) != 3 {
		t.Fatalf("expected 3 sequences, got %d", len(sequences))
	}
	if sequences[0].keys[0] != keyboardandmouse.VK_CONTROL ||
		sequences[0].keys[1] != keyboardandmouse.VK_C {
		t.Fatalf("unexpected Ctrl+C sequence: %v", sequences[0].keys)
	}
}

func TestParseKeyboardCommandRegularTextAndEscapes(t *testing.T) {
	sequences, err := parseKeyboardCommand(`Hello\{Über\}`)
	if err != nil {
		t.Fatalf("parseKeyboardCommand returned error: %v", err)
	}
	if len(sequences) != 1 || sequences[0].text != "Hello{Über}" {
		t.Fatalf("unexpected escaped text sequence: %+v", sequences)
	}
}

func TestParseKeyboardCommandInsideBraceSequences(t *testing.T) {
	sequences, err := parseKeyboardCommand("{Ctrl-K Ctrl-T}")
	if err != nil {
		t.Fatalf("parseKeyboardCommand returned error: %v", err)
	}
	if len(sequences) != 2 {
		t.Fatalf("expected 2 sequences, got %d", len(sequences))
	}
	if sequences[0].keys[0] != keyboardandmouse.VK_CONTROL ||
		sequences[0].keys[1] != keyboardandmouse.VK_K {
		t.Fatalf("unexpected Ctrl-K sequence: %v", sequences[0].keys)
	}
	if sequences[1].keys[0] != keyboardandmouse.VK_CONTROL ||
		sequences[1].keys[1] != keyboardandmouse.VK_T {
		t.Fatalf("unexpected Ctrl-T sequence: %v", sequences[1].keys)
	}
}
