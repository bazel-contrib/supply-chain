package main

import (
	"testing"

	spdx "github.com/spdx/tools-golang/spdx/v3/v3_0"
)

func TestSoftwarePurposes(t *testing.T) {
	// The entries of the SPDX 3.0.1 SoftwarePurpose vocabulary, spelled as the
	// spdx type of the component_type attribute does.
	for componentType, want := range map[string]spdx.SoftwarePurpose{
		"application":     spdx.SoftwarePurpose_Application,
		"archive":         spdx.SoftwarePurpose_Archive,
		"bom":             spdx.SoftwarePurpose_Bom,
		"configuration":   spdx.SoftwarePurpose_Configuration,
		"container":       spdx.SoftwarePurpose_Container,
		"data":            spdx.SoftwarePurpose_Data,
		"device":          spdx.SoftwarePurpose_Device,
		"deviceDriver":    spdx.SoftwarePurpose_DeviceDriver,
		"diskImage":       spdx.SoftwarePurpose_DiskImage,
		"documentation":   spdx.SoftwarePurpose_Documentation,
		"evidence":        spdx.SoftwarePurpose_Evidence,
		"executable":      spdx.SoftwarePurpose_Executable,
		"file":            spdx.SoftwarePurpose_File,
		"filesystemImage": spdx.SoftwarePurpose_FilesystemImage,
		"firmware":        spdx.SoftwarePurpose_Firmware,
		"framework":       spdx.SoftwarePurpose_Framework,
		"install":         spdx.SoftwarePurpose_Install,
		"library":         spdx.SoftwarePurpose_Library,
		"manifest":        spdx.SoftwarePurpose_Manifest,
		"model":           spdx.SoftwarePurpose_Model,
		"module":          spdx.SoftwarePurpose_Module,
		"operatingSystem": spdx.SoftwarePurpose_OperatingSystem,
		"other":           spdx.SoftwarePurpose_Other,
		"patch":           spdx.SoftwarePurpose_Patch,
		"platform":        spdx.SoftwarePurpose_Platform,
		"requirement":     spdx.SoftwarePurpose_Requirement,
		"source":          spdx.SoftwarePurpose_Source,
		"specification":   spdx.SoftwarePurpose_Specification,
		"test":            spdx.SoftwarePurpose_Test,
	} {
		if got, ok := softwarePurposes[componentType]; !ok || got != want {
			t.Errorf("softwarePurposes[%q] = %v, %v; want %v", componentType, got, ok, want)
		}
	}
	if len(softwarePurposes) != 29 {
		t.Errorf("softwarePurposes has %d entries, want 29", len(softwarePurposes))
	}
}
