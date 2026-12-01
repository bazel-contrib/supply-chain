package main

import (
	"testing"

	spdx "github.com/spdx/tools-golang/spdx/v3/v3_0"
)

func TestPrimaryPackagePurposes(t *testing.T) {
	for componentType, want := range map[string]string{
		"application":      "APPLICATION",
		"container":        "CONTAINER",
		"device":           "DEVICE",
		"file":             "FILE",
		"firmware":         "FIRMWARE",
		"framework":        "FRAMEWORK",
		"library":          "LIBRARY",
		"operating-system": "OPERATING-SYSTEM",
		"source":           "SOURCE",
		// SPDX 2.3 has no purpose for a platform: it is reported without one.
		"platform": "",
	} {
		if got, ok := primaryPackagePurposes[componentType]; !ok || got != want {
			t.Errorf("primaryPackagePurposes[%q] = %q, %v; want %q", componentType, got, ok, want)
		}
	}
	if len(primaryPackagePurposes) != 10 {
		t.Errorf("primaryPackagePurposes has %d entries, want 10", len(primaryPackagePurposes))
	}
}

func TestSoftwarePurposesCoverPlatformAndSource(t *testing.T) {
	if got := softwarePurposes["platform"]; got != spdx.SoftwarePurpose_Platform {
		t.Errorf("softwarePurposes[platform] = %v, want platform", got)
	}
	if got := softwarePurposes["source"]; got != spdx.SoftwarePurpose_Source {
		t.Errorf("softwarePurposes[source] = %v, want source", got)
	}
	if len(softwarePurposes) != len(primaryPackagePurposes) {
		t.Errorf("softwarePurposes has %d entries, primaryPackagePurposes %d; they list the same types", len(softwarePurposes), len(primaryPackagePurposes))
	}
}
