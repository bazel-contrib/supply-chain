# Rust (Cargo)

## Where the license is declared

`Cargo.toml` has two fields in `[package]` that declare a license:

| Field | Content |
| :---- | :------ |
| `license` | An SPDX expression, such as `MIT OR Apache-2.0`. |
| `license-file` | The path of a license file, for a license that is not an SPDX expression. |

The Cargo reference says crates.io reads `license` as an SPDX 2.3 expression made of
licenses from the SPDX list, and that `license-file` may be given in lieu of `license` for a
nonstandard license. A manifest can carry both, so read both when inspecting a crate.
crates.io reports such a crate's license as `non-standard`. The old `/` separator
(`MIT/Apache-2.0`) is deprecated.

Nothing ties a license file to one identifier of the expression. `LICENSE-MIT` and
`LICENSE-APACHE` are a habit, not an alias, so compare the file with the SPDX text
of the identifier before writing the mapping. `licensee` and `scancode-toolkit`
detect licenses from file contents.

## Inspecting a crate

A `.crate` file is a gzipped tarball:

```sh
curl -sSLO https://static.crates.io/crates/anyhow/anyhow-1.0.105.crate
shasum -a 256 anyhow-1.0.105.crate          # the sha256 to pin in http_archive
tar -tzf anyhow-1.0.105.crate | grep -i 'licen\|copying\|Cargo.toml'
tar -xzf anyhow-1.0.105.crate && grep -n '^license\|^repository' anyhow-1.0.105/Cargo.toml
```

`Cargo.toml` in the tarball is the manifest rewritten by `cargo package`, and
`Cargo.toml.orig` is the original. The registry reports the same data at
`https://crates.io/api/v1/crates/<name>/<version>` (`version.license`,
`version.checksum`). For the dependencies of a workspace:

```sh
cargo metadata --format-version 1 \
  | jq '.packages[] | {name, version, license, license_file}'
```

Unpack downloads into an empty directory.

## Mapping to targets

### `MIT OR Apache-2.0`: `anyhow` 1.0.105

The crate ships `LICENSE-MIT` and `LICENSE-APACHE`:

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_disjunction.bzl", "license_disjunction")

license_disjunction(
    name = "license",  # MIT OR Apache-2.0
    licenses = [":license_mit", ":license_apache_2_0"],
)

license(
    name = "license_mit",
    kind = "@package_metadata//licenses/spdx:MIT",
    text = "LICENSE-MIT",
)

license(
    name = "license_apache_2_0",
    kind = "@package_metadata//licenses/spdx:Apache-2.0",
    text = "LICENSE-APACHE",
)
```

The `expression` attribute generates the same graph:

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")

license(
    name = "license",
    expression = "MIT OR Apache-2.0",
    texts = {
        "MIT": "LICENSE-MIT",
        "Apache-2.0": "LICENSE-APACHE",
    },
)
```

### Only a license file: `ring` 0.16.20

The manifest has `license-file = "LICENSE"` and no `license`. The file is about 200
lines: it describes ISC-style code, code derived from OpenSSL and others, and warns
that it can drift from the source headers. It cannot be split per identifier, so the
whole file belongs to one custom kind:

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_kind.bzl", "license_kind")

license_kind(
    name = "ring_license_kind",
    full_name = "ring combined license (ISC-style, OpenSSL and others)",
    identifier = "LicenseRef-ring",
)

license(
    name = "license",
    kind = ":ring_license_kind",
    text = "LICENSE",
)
```

`LicenseRef-ring` is a name chosen for this example; SPDX only requires the
`LicenseRef-` prefix. `ring` 0.17 declares `Apache-2.0 AND ISC`, a plain
`license_conjunction`.

### Custom reference in an expression: `redisgears_core`

A git crate, not on crates.io (commit `5f21096fb7d4e9a640b31b5902f51037ecc00cb2` of
`github.com/RedisGears/RedisGears`), with `license = "LicenseRef-RSALv2 OR SSPL-1.0"`.
`licenses/RSALv2.txt` and `licenses/SSPLv1.txt` hold the texts, and the root
`LICENSE.txt` says the code is available under a choice of the two:

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_disjunction.bzl", "license_disjunction")
load("@package_metadata//licenses/rules:license_kind.bzl", "license_kind")

license_disjunction(
    name = "license",  # LicenseRef-RSALv2 OR SSPL-1.0
    licenses = [":rsalv2", ":sspl_1_0"],
    text = "LICENSE.txt",
)

license_kind(
    name = "rsalv2_kind",
    full_name = "Redis Source Available License 2.0",
    identifier = "LicenseRef-RSALv2",
)

license(
    name = "rsalv2",
    kind = ":rsalv2_kind",
    text = "licenses/RSALv2.txt",
)

license(
    name = "sspl_1_0",
    kind = "@package_metadata//licenses/spdx:SSPL-1.0",
    text = "licenses/SSPLv1.txt",
)
```

### `WITH` and `OR`: `rustix` 1.1.6

`WITH` binds tighter than `AND`, which binds tighter than `OR` (SPDX expression
syntax), so `Apache-2.0 WITH LLVM-exception OR Apache-2.0 OR MIT` is an `OR` of three
terms. The crate has `LICENSE-APACHE`, `LICENSE-MIT` and
`LICENSE-Apache-2.0_WITH_LLVM-exception`, which is the Apache-2.0 text followed by the
LLVM exception:

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_disjunction.bzl", "license_disjunction")
load("@package_metadata//licenses/rules:license_exception.bzl", "license_exception")

license_disjunction(
    name = "license",
    licenses = [":apache_llvm", ":apache", ":mit"],
)

license(
    name = "apache_llvm",
    exception = ":llvm_exception",
    kind = "@package_metadata//licenses/spdx:Apache-2.0",
    text = "LICENSE-APACHE",
)

license_exception(
    name = "llvm_exception",
    kind = "@package_metadata//licenses/spdx:llvm-exception",
    text = "LICENSE-Apache-2.0_WITH_LLVM-exception",
)

license(
    name = "apache",
    kind = "@package_metadata//licenses/spdx:Apache-2.0",
    text = "LICENSE-APACHE",
)

license(
    name = "mit",
    kind = "@package_metadata//licenses/spdx:MIT",
    text = "LICENSE-MIT",
)
```

The exception has no file of its own, so its target points at the combined file, which
contains the exception text. The Apache-2.0 text of `apache_llvm` is `LICENSE-APACHE`.

### Parentheses: `unicode-ident` 1.0.27

`(MIT OR Apache-2.0) AND Unicode-3.0`, with `LICENSE-MIT`, `LICENSE-APACHE` and
`LICENSE-UNICODE` in the crate. Parentheses are nesting:

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_conjunction.bzl", "license_conjunction")
load("@package_metadata//licenses/rules:license_disjunction.bzl", "license_disjunction")

license_conjunction(
    name = "license",
    licenses = [":mit_or_apache", ":unicode"],
)

license_disjunction(
    name = "mit_or_apache",
    licenses = [":mit", ":apache"],
)

license(name = "unicode", kind = "@package_metadata//licenses/spdx:Unicode-3.0", text = "LICENSE-UNICODE")
license(name = "mit", kind = "@package_metadata//licenses/spdx:MIT", text = "LICENSE-MIT")
license(name = "apache", kind = "@package_metadata//licenses/spdx:Apache-2.0", text = "LICENSE-APACHE")
```

## Examples

From the 500 most downloaded crates (counts in the last column).

| Case | Example | Crates |
| :--- | :------ | -----: |
| Single identifier | `tokio` 1.54.2 `MIT` | |
| `OR` | `syn` 3.0.10 `MIT OR Apache-2.0` | 323 |
| `AND` | `ring` 0.17.14 `Apache-2.0 AND ISC` | 9 |
| `WITH` | `rustix` 1.1.6 `Apache-2.0 WITH LLVM-exception OR Apache-2.0 OR MIT` | 7 |
| Parentheses | `unicode-ident` 1.0.27 `(MIT OR Apache-2.0) AND Unicode-3.0` | 5 |
| Deprecated `/` | `version_check` 0.9.5 `MIT/Apache-2.0`; `fnv` 1.0.7 `Apache-2.0 / MIT` | 29 |
| `LicenseRef-` | `redisgears_core` (git crate) | 0 |
| `license-file` | `ring` 0.16.20 | 0 |

## Caveats

- Published crates can leave license files out of the package (`include` and
  `exclude` in `Cargo.toml`). Read the tarball, not the repository.
- A workspace member can inherit `license.workspace = true`; `cargo metadata`
  resolves it.
- The declaration is the author's claim. Cargo does not check it against the files.
