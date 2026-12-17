# npm (JavaScript)

## Where the license is declared

The `license` field of `package.json`. The npm documentation describes these forms:

| Value | Meaning |
| :---- | :------ |
| An SPDX identifier or expression: `ISC`, `(MIT OR Apache-2.0)` | The license. |
| `SEE LICENSE IN <filename>` | A license without an SPDX identifier, or a custom one, described by a file at the top level of the package. |
| `UNLICENSED` | No right to use the package is granted. |
| `"licenses": [{ "type": ..., "url": ... }]` | The old array form. Deprecated. |

npm always includes `LICENSE` and `LICENCE` files (any case and extension) in the
published package. As in Cargo, nothing says which file belongs to which identifier
of an expression. A custom license appears either as `SEE LICENSE IN` or as a `LicenseRef-`
identifier in the expression (see `@livekit/local-inference` below). With
`SEE LICENSE IN`, you choose the `LicenseRef-` identifier when you declare the
`license_kind`.

## Inspecting a package

```sh
npm view jszip@3.10.2 license dist.tarball dist.integrity
npm pack jszip@3.10.2
tar -tzf jszip-3.10.2.tgz | grep -i 'licen\|package.json'
tar -xzf jszip-3.10.2.tgz && grep -n '"license' package/package.json
```

Tarball entries are under a `package/` directory (`strip_prefix = "package"` in
`http_archive`). Unpack it into an empty directory, and do not run install
scripts from it. Packages listed in `bundleDependencies` are included in the tarball
and have their own licenses.

## Mapping to targets

### `(MIT OR GPL-3.0-or-later)`: `jszip` 3.10.2

The tarball has one license file, `LICENSE.markdown`. It begins "JSZip is dual
licensed. At your choice you may use it under the MIT license *or* the GPLv3
license." and contains both texts, so it is the `text` of the `license_disjunction`, the
fallback of the identifiers without a file of their own:

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_disjunction.bzl", "license_disjunction")

license_disjunction(
    name = "license",  # (MIT OR GPL-3.0-or-later)
    licenses = [":license_mit", ":license_gpl_3_0_or_later"],
    text = "LICENSE.markdown",
)

license(
    name = "license_mit",
    kind = "@package_metadata//licenses/spdx:MIT",
)

license(
    name = "license_gpl_3_0_or_later",
    kind = "@package_metadata//licenses/spdx:GPL-3.0-or-later",
)
```

### `SEE LICENSE IN license.md`: `tinymce` 8.11.1

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_kind.bzl", "license_kind")

license_kind(
    name = "tinymce_kind",
    full_name = "TinyMCE license",
    identifier = "LicenseRef-tinymce",
)

license(
    name = "license",
    kind = ":tinymce_kind",
    text = "license.md",
)
```

### An SPDX license and a custom one: `@livekit/local-inference` 0.3.2

`Apache-2.0 AND LicenseRef-LiveKit-Model`, with `LICENSE` and `MODEL_LICENSE` in the
tarball:

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_conjunction.bzl", "license_conjunction")
load("@package_metadata//licenses/rules:license_kind.bzl", "license_kind")

license_conjunction(
    name = "license",
    licenses = [":apache", ":livekit_model"],
)

license(
    name = "apache",
    kind = "@package_metadata//licenses/spdx:Apache-2.0",
    text = "LICENSE",
)

license_kind(
    name = "livekit_model_kind",
    full_name = "LiveKit model license",
    identifier = "LicenseRef-LiveKit-Model",
)

license(
    name = "livekit_model",
    kind = ":livekit_model_kind",
    text = "MODEL_LICENSE",
)
```

`UNLICENSED` has no SPDX identifier. If the SBOM must contain such a package, declare
a `license_kind` of your own (for example `LicenseRef-UNLICENSED`).

## Examples

From the 23,003 names of the `npm-high-impact` list (22,786 answered).

| Case | Example | Packages |
| :--- | :------ | -------: |
| Single identifier | `lodash` 4.18.1 `MIT` | |
| `OR` | `type-fest` 6.0.3 `(MIT OR CC0-1.0)`; `rc` 1.2.8 has three | 137 |
| `AND` | `pako` 3.0.3 `(MIT AND Zlib)`; `victory-vendor` 38.2.0 `MIT AND ISC AND BSD-3-Clause` | 73 |
| `WITH` | `@bytecodealliance/preview2-shim` 0.32.0 `(Apache-2.0 WITH LLVM-exception)`; `mousetrap` 1.6.5 | 10 |
| Parentheses mixing `AND` and `OR` | - | 0 |
| `LicenseRef-` | `@livekit/local-inference` 0.3.2; `@progress/kendo-ui` 2026.4.1214 `LicenseRef-LICENSE` | 1 |
| `SEE LICENSE IN` | `tinymce` 8.11.1 | 289 |
| `UNLICENSED` | `@tencent-connect/qqbot-connector` 1.2.0 | 1 |
| A URL | `highcharts` 13.1.1 `https://www.highcharts.com/license` | 1 |
| Deprecated array | `busboy` 1.6.0 | 37 |
| No `license` | | 26 |

`@progress/kendo-ui` was read separately and is not part of the counts.

## Caveats

- The expression is the author's claim. The tarball can hold code under other
  licenses, and so can bundled dependencies.
- A tarball can lack a file that the repository has (`files` in `package.json`,
  `.npmignore`). Check the tarball.
