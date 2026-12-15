package provenance

// ComponentType classifies the kind of software component a Bazel target
// produces.
//
// The values match the component types defined by the [CycloneDX]
// specification, so they can be used verbatim when generating a CycloneDX SBOM.
//
// [CycloneDX]: https://cyclonedx.org/docs/1.6/json/#components_items_type
type ComponentType string

const (
	// ComponentTypeApplication is a software application, e.g. a binary or a
	// test.
	ComponentTypeApplication ComponentType = "application"

	// ComponentTypeContainer is a packaging and/or runtime format, e.g. an OCI
	// image.
	ComponentTypeContainer ComponentType = "container"

	// ComponentTypeDevice is a hardware device such as a processor or chip-set.
	ComponentTypeDevice ComponentType = "device"

	// ComponentTypeFile is a computer file, e.g. the output of a `filegroup`.
	ComponentTypeFile ComponentType = "file"

	// ComponentTypeFirmware is special software that provides low-level control
	// over a device's hardware.
	ComponentTypeFirmware ComponentType = "firmware"

	// ComponentTypeFramework is a software framework.
	ComponentTypeFramework ComponentType = "framework"

	// ComponentTypeLibrary is a software library. This is the default for
	// targets that are not otherwise classified.
	ComponentTypeLibrary ComponentType = "library"

	// ComponentTypeOperatingSystem is a software operating system without
	// regard to deployment model.
	ComponentTypeOperatingSystem ComponentType = "operating-system"

	// ComponentTypePlatform is a runtime environment which interprets or
	// executes software.
	ComponentTypePlatform ComponentType = "platform"

	// ComponentTypeSource is source code, e.g. an unbuilt source file or
	// archive.
	ComponentTypeSource ComponentType = "source"
)
