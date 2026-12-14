<!-- Generated with Stardoc: http://skydoc.bazel.build -->

Declares rule `license_exception`.

<a id="license_exception"></a>

## license_exception

<pre>
load("@package_metadata//licenses/rules:license_exception.bzl", "license_exception")

license_exception(*, <a href="#license_exception-name">name</a>, <a href="#license_exception-kind">kind</a>, <a href="#license_exception-text">text</a>, <a href="#license_exception-tags">tags</a>, <a href="#license_exception-visibility">visibility</a>)
</pre>

Rule for declaring a license exception with the text of its license file.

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


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="license_exception-name"></a>name |  A unique name for this target.   |  none |
| <a id="license_exception-kind"></a>kind |  The `license_exception_kind` of the exception. Targets for all SPDX license exceptions are predeclared in `@package_metadata//licenses/spdx`.   |  none |
| <a id="license_exception-text"></a>text |  The [File](https://bazel.build/rules/lib/builtins/File) with the text of the exception. Optional: the text of an exception of the SPDX list is also known from the list.   |  `None` |
| <a id="license_exception-tags"></a>tags |  A list of arbitrary tags to apply to this target.   |  `None` |
| <a id="license_exception-visibility"></a>visibility |  The visibility of this target.   |  `None` |


