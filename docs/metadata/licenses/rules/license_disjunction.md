<!-- Generated with Stardoc: http://skydoc.bazel.build -->

Declares rule `license_disjunction`.

<a id="license_disjunction"></a>

## license_disjunction

<pre>
load("@package_metadata//licenses/rules:license_disjunction.bzl", "license_disjunction")

license_disjunction(*, <a href="#license_disjunction-name">name</a>, <a href="#license_disjunction-licenses">licenses</a>, <a href="#license_disjunction-text">text</a>, <a href="#license_disjunction-tags">tags</a>, <a href="#license_disjunction-visibility">visibility</a>)
</pre>

Rule for combining licenses of which the package is available under any one (`OR`).

The `licenses` are `license` targets or other `license_conjunction` and
`license_disjunction` targets, which nest as the parentheses of an SPDX
license expression. Each `license` has the text of its own license file.
Like a `license`, this target is typically passed to the `attributes` of a
`package_metadata` target.

Usage:

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_disjunction.bzl", "license_disjunction")

license_disjunction(
    name = "expression",  # `MIT OR Apache-2.0`
    licenses = [
        ":mit",
        ":apache_2_0",
    ],
)

license(
    name = "mit",
    kind = "@package_metadata//licenses/spdx:MIT",
    text = "LICENSE-MIT",
)

license(
    name = "apache_2_0",
    kind = "@package_metadata//licenses/spdx:Apache-2.0",
    text = "LICENSE-APACHE",
)
```

The `license` macro generates these targets from an SPDX license expression.


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="license_disjunction-name"></a>name |  A unique name for this target.   |  none |
| <a id="license_disjunction-licenses"></a>licenses |  At least two `license`, `license_conjunction` or `license_disjunction` targets.   |  none |
| <a id="license_disjunction-text"></a>text |  The [File](https://bazel.build/rules/lib/builtins/File) with the text of a license file that covers the licenses of this expression that have no license file of their own.   |  `None` |
| <a id="license_disjunction-tags"></a>tags |  A list of arbitrary tags to apply to this target.   |  `None` |
| <a id="license_disjunction-visibility"></a>visibility |  The visibility of this target.   |  `None` |


