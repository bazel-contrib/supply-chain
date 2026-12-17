<!-- Generated with Stardoc: http://skydoc.bazel.build -->

Declares rule `license_exception_kind`.

<a id="license_exception_kind"></a>

## license_exception_kind

<pre>
load("@package_metadata//licenses/rules:license_exception_kind.bzl", "license_exception_kind")

license_exception_kind(*, <a href="#license_exception_kind-name">name</a>, <a href="#license_exception_kind-identifier">identifier</a>, <a href="#license_exception_kind-full_name">full_name</a>, <a href="#license_exception_kind-deprecation">deprecation</a>, <a href="#license_exception_kind-tags">tags</a>, <a href="#license_exception_kind-visibility">visibility</a>)
</pre>

Rule for declaring `LicenseExceptionInfo`.

A `license_exception_kind` identifies an SPDX license exception, which is
only valid with a license in a `WITH` expression and is never a standalone
license. A `license_exception` refers to it to add the text of the
exception.

Targets for all [SPDX license exceptions](https://spdx.org/licenses/exceptions-index.html)
are predeclared in `@package_metadata//licenses/spdx`.

Usage:

```starlark
load("@package_metadata//licenses/rules:license_exception_kind.bzl", "license_exception_kind")

license_exception_kind(
    name = "acme_linking_kind",
    full_name = "ACME linking exception",
    identifier = "AdditionRef-acme-linking",
)
```


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="license_exception_kind-name"></a>name |  A unique name for this target.   |  none |
| <a id="license_exception_kind-identifier"></a>identifier |  Required. The unique identifier of the exception (e.g., `Classpath-exception-2.0`). Custom exceptions must use an `AdditionRef-<idstring>` identifier.   |  none |
| <a id="license_exception_kind-full_name"></a>full_name |  Required. The (human readable) name of the exception.   |  none |
| <a id="license_exception_kind-deprecation"></a>deprecation |  An optional message explaining why this target is deprecated.   |  `None` |
| <a id="license_exception_kind-tags"></a>tags |  A list of arbitrary tags to apply to this target.   |  `None` |
| <a id="license_exception_kind-visibility"></a>visibility |  The visibility of this target.   |  `None` |


