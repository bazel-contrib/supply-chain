"""Declares rule `license_exception`."""

load("//licenses/private:rules.bzl", "license_exception_rule")

visibility("public")

def license_exception(
        # Disallow unnamed attributes.
        *,
        name,
        kind,
        text = None,
        # Common attributes (subset since this target is non-configurable).
        tags = None,
        visibility = None):
    """Rule for declaring a license exception with the text of its license file.

    A `license_exception` is the exception of a `license` (`WITH`). It refers
    to the `license_exception_kind` that identifies the exception, and adds the
    text of the exception.

    Usage:

    ```starlark
    load("@package_metadata//licenses/rules:license_exception.bzl", "license_exception")

    license_exception(
        name = "llvm_exception",
        kind = "@package_metadata//licenses/spdx:llvm-exception",
        text = "LICENSE-LLVM-EXCEPTION",
    )
    ```

    Args:
      name: A unique name for this target.
      kind: The `license_exception_kind` of the exception. Targets for all SPDX
        license exceptions are predeclared in `@package_metadata//licenses/spdx`.
      text: The [File](https://bazel.build/rules/lib/builtins/File) with the
        text of the exception. Optional: the text of an exception of the SPDX
        list is also known from the list.
      tags: A list of arbitrary tags to apply to this target.
      visibility: The visibility of this target.
    """

    license_exception_rule(
        name = name,
        kind = kind,
        text = text,
        tags = tags,
        visibility = visibility,
        applicable_licenses = [],
    )
