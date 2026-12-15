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

## Pitfalls

- The expression is the author's claim. The tarball may contain code under other
  licenses, and `node_modules` dependencies bundled in a package
  (`bundledDependencies`) have their own.
- A package can lack the file in its tarball even when the repository has it
  (the `files` field and `.npmignore`). Check the tarball.
