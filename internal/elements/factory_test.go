// factory_test.go - Tests for element factory functionality
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

package elements

import (
	"reflect"
	"testing"
)

func TestRegisteredElementFactories(t *testing.T) {
	tests := []struct {
		typeName string
		id       string
		key      string
	}{
		{typeName: "VOLUME", id: "factory-volume", key: "volume/factory-volume"},
		{typeName: "midi", id: "factory-midi", key: "midi/factory-midi"},
	}

	for _, test := range tests {
		element, err := NewElement(test.typeName, test.id)
		if err != nil {
			t.Fatalf("NewElement(%q) returned error: %v", test.typeName, err)
		}
		if got := element.GetKey(); got != test.key {
			t.Errorf("NewElement(%q).GetKey() = %q, want %q", test.typeName, got, test.key)
		}
	}

	if _, err := NewElement("unknown", "id"); err == nil {
		t.Fatal("NewElement() expected an error for an unregistered type")
	}

	if got, want := FactoryNames(), []string{"device", "input", "keyboard", "midi", "output", "volume", "window"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("FactoryNames() = %v, want %v", got, want)
	}
}

// End.
