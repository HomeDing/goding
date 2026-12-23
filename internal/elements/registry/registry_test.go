// registry_test.go - Tests for the element registry
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

package registry

import (
	"testing"

	"github.com/HomeDing/goding/internal/common"
)

// Define a testElement struct that implements the common.Element interface for testing purposes.

type testElement struct {
	key string
}

func (e *testElement) GetKey() string {
	return e.key
}

func (e *testElement) IsActive() bool {
	return false
}

func (e *testElement) Get(key string) string {
	return ""
}

func (e *testElement) Set(key, value string) bool {
	return false
}

func (e *testElement) Start() {
}

func (e *testElement) Stop() {
}

func (e *testElement) State() map[string]string {
	return map[string]string{}
}

// ===== Test Cases =====

func TestRegisterAndFindUsePointerIdentity(t *testing.T) {
	elementRegistry = map[string]common.Element{}

	el := &testElement{key: "lamp/lamp1"}
	Register(el)

	got1 := FindByKey(el.GetKey())
	if got1 == nil {
		t.Fatal("expected element to be found")
	}

	if got1 != el {
		t.Fatalf("expected registry to preserve pointer identity")
	}

	got2 := FindByKey("lamp/nonexistent")
	if got2 != nil {
		t.Fatal("expected unregistered element was found")
	}

}

func TestFindAllMatchesElementKeys(t *testing.T) {
	elementRegistry = map[string]common.Element{}

	volume := &testElement{key: "volume/main"}
	otherVolume := &testElement{key: "volume/secondary"}
	midi := &testElement{key: "midi/controller"}
	Register(volume)
	Register(otherVolume)
	Register(midi)

	got := FindAll(`^volume/`)
	if len(got) != 2 {
		t.Fatalf("expected 2 matching elements, got %d", len(got))
	}
	if got[0] != volume || got[1] != otherVolume {
		t.Fatalf("unexpected matching elements: %#v", got)
	}
}

func TestFindAllReturnsEmptyForNoMatchOrInvalidRegexp(t *testing.T) {
	elementRegistry = map[string]common.Element{}
	Register(&testElement{key: "volume/main"})

	if got := FindAll(`^midi/`); len(got) != 0 {
		t.Fatalf("expected no matching elements, got %d", len(got))
	}
	if got := FindAll(`[invalid`); len(got) != 0 {
		t.Fatalf("expected no matching elements for invalid regexp, got %d", len(got))
	}
}

// End.
