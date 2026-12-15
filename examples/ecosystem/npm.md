# npm (JavaScript)

Status of the facts below: `jszip` 3.10.2 was read from the npm registry and its
tarball was downloaded and listed. `npm` itself was not run. Statements marked
*(from memory)* were not checked.

## Where a package declares its license

`package.json`, field `license`: an SPDX expression. `jszip` 3.10.2 declares:

```json
"license": "(MIT OR GPL-3.0-or-later)"
```

Other forms *(from memory)*:

| Value | Meaning |
| :---- | :------ |
| `"SEE LICENSE IN <file>"` | A custom license, described by the named file. |
| `"UNLICENSED"` | No license is granted. |
| `"licenses": [{ "type": ..., "url": ... }]` | Deprecated array form. Old packages still have it. |

There is no `LicenseRef-`. A custom license is the `SEE LICENSE IN` form, and
you choose the `LicenseRef-` identifier when you declare the `license_kind`.

License files are shipped in the tarball *(from memory: npm always includes
`LICENSE`-style files)*. As in Cargo, nothing links a file to an identifier of
the expression.

## Introspecting a package

```sh
npm view <name>@<version> license dist.tarball dist.integrity   # registry metadata
npm pack <name>@<version>                                       # download the tarball
tar -tzf <name>-<version>.tgz | grep -i 'licen\|copying\|package.json'
tar -xzf <name>-<version>.tgz && grep -n '"license' package/package.json
```

The files of a tarball are under a `package/` prefix (verified) (`strip_prefix = "package"`
in `http_archive`). Unpack into an empty directory of its own, and never run
install scripts from it.

For a whole dependency tree, use a license checker over `node_modules`, or read
the lockfile with `npm ls --all --json` and query each package.

## Mapping to targets

### `(MIT OR GPL-3.0-or-later)`: `jszip`

The tarball has a single license file, `LICENSE.markdown`. It starts with "JSZip
is dual licensed. At your choice you may use it under the MIT license *or* the
GPLv3 license." and holds the text of both. There is no per-license file, so
both `license` targets point at the same file:

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_disjunction.bzl", "license_disjunction")

license_disjunction(
    name = "license",  # (MIT OR GPL-3.0-or-later)
    licenses = [":license_mit", ":license_gpl_3_0_or_later"],
)

license(
    name = "license_mit",
    kind = "@package_metadata//licenses/spdx:MIT",
    text = "LICENSE.markdown",  # holds both licenses
)

license(
    name = "license_gpl_3_0_or_later",
    kind = "@package_metadata//licenses/spdx:GPL-3.0-or-later",
    text = "LICENSE.markdown",  # the same file
)
```

When one file covers several licenses, give every `license` the same `text`, or
put it on the `license_disjunction` (its `text` covers what the licenses have no
file for).

### `SEE LICENSE IN LICENSE.txt`

```starlark
license_kind(
    name = "acme_kind",
    full_name = "Acme license",
    identifier = "LicenseRef-acme",
)

license(
    name = "license",
    kind = ":acme_kind",
    text = "LICENSE.txt",
)
```

## Examples by case

Found by reading the `latest` of each of the 23,003 names of the
`npm-high-impact` list through the registry (22,786 answered, read 2026-12-14).

| Case | Example | Found |
| :--- | :------ | :---- |
| Single SPDX id | `lodash` 4.18.1 `MIT` | most |
| `OR` | `type-fest` 6.0.3 `(MIT OR CC0-1.0)`; `rc` 1.2.8 has three | 137 |
| `AND` | `pako` 3.0.3 `(MIT AND Zlib)`; `victory-vendor` 38.2.0 `MIT AND ISC AND BSD-3-Clause` | 73 |
| `WITH` exception | `@bytecodealliance/preview2-shim` 0.32.0 `(Apache-2.0 WITH LLVM-exception)`; `mousetrap` 1.6.5 `Apache-2.0 WITH LLVM-exception` | 10 |
| Parentheses mixing `AND` and `OR` | **none found** | 0 |
| `LicenseRef-` | `@livekit/local-inference` 0.3.2 `Apache-2.0 AND LicenseRef-LiveKit-Model`; `@progress/kendo-ui` 2026.4.1214 `LicenseRef-LICENSE` (read separately, not part of the scan) | 1 in the scan |
| `SEE LICENSE IN <file>` | `tinymce` 8.11.1 `SEE LICENSE IN license.md` | 289 |
| `UNLICENSED` | `@tencent-connect/qqbot-connector` 1.2.0 | 1 |
| A URL | `highcharts` 13.1.1 `https://www.highcharts.com/license` | 1 |
| Deprecated `licenses` array | `busboy` 1.6.0 `[{"type": "MIT", "url": ...}]` | 37 |
| No declaration | | 26 |

`@livekit/local-inference` is an `AND` of an SPDX license and a custom one:

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_conjunction.bzl", "license_conjunction")
load("@package_metadata//licenses/rules:license_kind.bzl", "license_kind")

license_conjunction(
    name = "license",  # Apache-2.0 AND LicenseRef-LiveKit-Model
    licenses = [":apache", ":livekit_model"],
)

license(
    name = "apache",
    kind = "@package_metadata//licenses/spdx:Apache-2.0",
    text = "LICENSE",  # check the real file name in the tarball
)

license_kind(
    name = "livekit_model_kind",
    full_name = "LiveKit model license",
    identifier = "LicenseRef-LiveKit-Model",
)

license(
    name = "livekit_model",
    kind = ":livekit_model_kind",
    text = "LICENSE-MODEL",  # placeholder: look in the tarball
)
```

`UNLICENSED` grants no license, and has no SPDX identifier to point at. Declare
a `license_kind` of your own (for example `LicenseRef-UNLICENSED`) if the SBOM
must contain the package.

## Pitfalls

- The expression is the author's claim. The tarball may contain code under other
  licenses, and `node_modules` dependencies bundled in a package
  (`bundledDependencies`) have their own.
- A package can lack the file in its tarball even when the repository has it
  (the `files` field and `.npmignore`). Check the tarball.
