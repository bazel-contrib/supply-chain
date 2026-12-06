package main

import (
	"testing"

	cdx "github.com/CycloneDX/cyclonedx-go"
)

func TestCyclonedxTypes(t *testing.T) {
	// The values of `component.type` in the CycloneDX 1.6 schema.
	for componentType, want := range map[string]cdx.ComponentType{
		"application":            cdx.ComponentTypeApplication,
		"framework":              cdx.ComponentTypeFramework,
		"library":                cdx.ComponentTypeLibrary,
		"container":              cdx.ComponentTypeContainer,
		"platform":               cdx.ComponentTypePlatform,
		"operating-system":       cdx.ComponentTypeOS,
		"device":                 cdx.ComponentTypeDevice,
		"device-driver":          cdx.ComponentTypeDeviceDriver,
		"firmware":               cdx.ComponentTypeFirmware,
		"file":                   cdx.ComponentTypeFile,
		"machine-learning-model": cdx.ComponentTypeMachineLearningModel,
		"data":                   cdx.ComponentTypeData,
		"cryptographic-asset":    cdx.ComponentTypeCryptographicAsset,
	} {
		if got, ok := cyclonedxTypes[componentType]; !ok || got != want {
			t.Errorf("cyclonedxTypes[%q] = %q, %v; want %q", componentType, got, ok, want)
		}
		if string(want) != componentType {
			t.Errorf("%q is not the CycloneDX spelling of %q", componentType, want)
		}
	}
	if len(cyclonedxTypes) != 13 {
		t.Errorf("cyclonedxTypes has %d entries, want 13", len(cyclonedxTypes))
	}
}
