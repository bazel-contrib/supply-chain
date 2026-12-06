package main

import (
	"testing"

	spdx "github.com/spdx/tools-golang/spdx/v3/v3_0"
)

func TestPrimaryPackagePurposes(t *testing.T) {
	for componentType, want := range map[string]string{
		"application":     "APPLICATION",
		"archive":         "ARCHIVE",
		"bom":             "OTHER",
		"configuration":   "OTHER",
		"container":       "CONTAINER",
		"data":            "OTHER",
		"device":          "DEVICE",
		"deviceDriver":    "OTHER",
		"diskImage":       "OTHER",
		"documentation":   "OTHER",
		"evidence":        "OTHER",
		"executable":      "OTHER",
		"file":            "FILE",
		"filesystemImage": "OTHER",
		"firmware":        "FIRMWARE",
		"framework":       "FRAMEWORK",
		"install":         "INSTALL",
		"library":         "LIBRARY",
		"manifest":        "OTHER",
		"model":           "OTHER",
		"module":          "OTHER",
		"operatingSystem": "OPERATING-SYSTEM",
		"other":           "OTHER",
		"patch":           "OTHER",
		"platform":        "OTHER",
		"requirement":     "OTHER",
		"source":          "SOURCE",
		"specification":   "OTHER",
		"test":            "OTHER",
	} {
		if got, ok := primaryPackagePurposes[componentType]; !ok || got != want {
			t.Errorf("primaryPackagePurposes[%q] = %q, %v; want %q", componentType, got, ok, want)
		}
	}
	if len(primaryPackagePurposes) != 29 {
		t.Errorf("primaryPackagePurposes has %d entries, want 29", len(primaryPackagePurposes))
	}
}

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
	if len(softwarePurposes) != len(primaryPackagePurposes) {
		t.Errorf("softwarePurposes has %d entries, primaryPackagePurposes %d; they list the same types", len(softwarePurposes), len(primaryPackagePurposes))
	}
}
