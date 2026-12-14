<!-- Generated with Stardoc: http://skydoc.bazel.build -->

Declares provider `LicenseExpressionInfo`.

<a id="LicenseExpressionInfo"></a>

## LicenseExpressionInfo

<pre>
load("@package_metadata//licenses/providers:license_expression_info.bzl", "LicenseExpressionInfo")

LicenseExpressionInfo(*, <a href="#LicenseExpressionInfo-operator">operator</a>, <a href="#LicenseExpressionInfo-operands">operands</a>, <a href="#LicenseExpressionInfo-kind">kind</a>, <a href="#LicenseExpressionInfo-or_later">or_later</a>, <a href="#LicenseExpressionInfo-exception">exception</a>, <a href="#LicenseExpressionInfo-text">text</a>)
</pre>

A node in the graph of a parsed
[SPDX license expression](https://spdx.github.io/spdx-spec/v3.0.1/annexes/spdx-license-expressions/).

Leaf nodes reference a `LicenseKindInfo`; inner nodes combine other nodes with
`AND`, `OR` or `WITH`.

**FIELDS**

| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="LicenseExpressionInfo-operator"></a>operator | `None` for a leaf node, otherwise the string `AND`, `OR` or `WITH`. | `None` |
| <a id="LicenseExpressionInfo-operands"></a>operands | A [list](https://bazel.build/rules/lib/core/list) of `LicenseExpressionInfo`: at least two for `AND`/`OR`, exactly one (the licensed leaf) for `WITH`, empty for a leaf node. | `[]` |
| <a id="LicenseExpressionInfo-kind"></a>kind | The `LicenseKindInfo` of a leaf node, otherwise `None`. | `None` |
| <a id="LicenseExpressionInfo-or_later"></a>or_later | For a leaf node, a [bool](https://bazel.build/rules/lib/core/bool) indicating that the license was followed by `+` in the expression (e.g., `GPL-3.0+`), meaning that the license or any later version applies. `kind` is the license as written, not a resolved `-or-later` identifier. | `False` |
| <a id="LicenseExpressionInfo-exception"></a>exception | For `WITH` nodes, the `LicenseExceptionInfo` of the license exception (e.g., `Classpath-exception-2.0`); otherwise `None`. Its `text` is the license file of the exception, if it has one. | `None` |
| <a id="LicenseExpressionInfo-text"></a>text | For a leaf node, the [File](https://bazel.build/rules/lib/builtins/File) with the text of its license, or `None` if it has no license file of its own. | `None` |


