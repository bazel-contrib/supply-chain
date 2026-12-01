package main

import (
	"testing"

	cdx "github.com/CycloneDX/cyclonedx-go"
)

func TestCyclonedxTypes(t *testing.T) {
	for componentType, want := range map[string]cdx.ComponentType{
		"application":      cdx.ComponentTypeApplication,
		"container":        cdx.ComponentTypeContainer,
		"device":           cdx.ComponentTypeDevice,
		"file":             cdx.ComponentTypeFile,
		"firmware":         cdx.ComponentTypeFirmware,
		"framework":        cdx.ComponentTypeFramework,
		"library":          cdx.ComponentTypeLibrary,
		"operating-system": cdx.ComponentTypeOS,
		"platform":         cdx.ComponentTypePlatform,
		// CycloneDX has no type for source code.
		"source": cdx.ComponentTypeFile,
	} {
		if got, ok := cyclonedxTypes[componentType]; !ok || got != want {
			t.Errorf("cyclonedxTypes[%q] = %q, %v; want %q", componentType, got, ok, want)
		}
	}
	if len(cyclonedxTypes) != 10 {
		t.Errorf("cyclonedxTypes has %d entries, want 10", len(cyclonedxTypes))
	}
}
