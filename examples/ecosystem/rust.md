# Rust (Cargo)

## Where a crate declares its license

A crate declares its license in `Cargo.toml`, in one of two mutually
exclusive fields of `[package]`:

| Field | Meaning |
| :---- | :------ |
| `license = "<SPDX expression>"` | An SPDX license expression, e.g. `MIT OR Apache-2.0`. |
| `license-file = "<path>"` | The path of a license file, for a license that is not an SPDX expression. crates.io reports the license of such a crate as `non-standard`. |

Cargo has no field that links a license file to an identifier of the
expression. The files are shipped in the crate, and which one belongs to which
identifier is a convention, not data. `LICENSE-MIT` and `LICENSE-APACHE` are
common, but are not official aliases of `MIT` and `Apache-2.0`. Confirm a
mapping by comparing the content of the file with the SPDX text of the
identifier (tools such as `askalono`, `licensee`, `scancode-toolkit`,
`cargo-about` or `cargo-deny` do this), and only then write it in the `BUILD`
file.

The Cargo reference says that crates.io interprets `license` as an SPDX 2.3
expression whose names must be known licenses from the SPDX license list, and
that a package with a nonstandard license should use `license-file` instead. A
`LicenseRef-` is not on that list, so a crate published to crates.io is expected
to use `license-file` for a custom license. `LicenseRef-` in `license` shows up
in crates that are not published there, see the third example.

## Introspecting a crate

A published `.crate` is a gzipped tarball. Download and read it:

```sh
mkdir anyhow && cd anyhow
curl -sSL -o anyhow.crate https://static.crates.io/crates/anyhow/anyhow-1.0.105.crate
shasum -a 256 anyhow.crate                          # the sha256 to pin in http_archive
tar -tzf anyhow.crate | grep -i 'licen\|copying\|Cargo.toml'
tar -xzf anyhow.crate
grep -n '^license\|^version\|^repository' anyhow-1.0.105/Cargo.toml
```

- `Cargo.toml` is the manifest rewritten by `cargo package`, and
  `Cargo.toml.orig` is the author's original.
- The registry reports the same data without downloading the crate:
  `https://crates.io/api/v1/crates/<name>/<version>` has `version.license` and
  `version.checksum`.
- With cargo and `jq`, for the dependencies of a workspace:

  ```sh
  cargo metadata --format-version 1 \
    | jq '.packages[] | select(.name=="anyhow") | {name, version, license, license_file}'
  ```

  `license_file` is only set when the crate uses `license-file`.
- Inspect downloaded crates in an empty directory of their own, not in a
  directory that contains scripts, and do not run anything from them.

## Mapping to targets

Use `http_archive` with the crate tarball (`strip_prefix = "<name>-<version>"`)
and a `build_file` that declares the metadata, or the `package_metadata`
injection of the rule set that builds the crates. Label the license files of the
crate in `text`.

### `license = "MIT OR Apache-2.0"`: `anyhow` 1.0.105

The crate ships `LICENSE-MIT` and `LICENSE-APACHE`. Each identifier gets its own
`license` with its own file:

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

The `expression` shorthand generates the same graph:

```starlark
license(
    name = "license",
    expression = "MIT OR Apache-2.0",
    texts = {
        "MIT": "LICENSE-MIT",
        "Apache-2.0": "LICENSE-APACHE",
    },
)
```

### `license-file = "LICENSE"`: `ring` 0.16.20

The manifest has no `license`, so there is no expression. The `LICENSE` file
(about 200 lines) is a combined text that describes ISC-style code, code derived
from OpenSSL and others, and warns that it can drift from the source headers.
There is no way to split it per identifier, so the whole file belongs to one
custom license kind:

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

`LicenseRef-ring` is a name chosen by the author of the `BUILD` file. SPDX only
requires the `LicenseRef-` prefix. Later versions of `ring` (0.17.x) declare
`Apache-2.0 AND ISC` instead, which is a plain `license_conjunction`.

### `license = "LicenseRef-RSALv2 OR SSPL-1.0"`: `redisgears_core`

`redisgears_core`, from `github.com/RedisGears/RedisGears` (read at commit
`5f21096fb7d4e9a640b31b5902f51037ecc00cb2`, version `99.99.99`, a git crate
that is not on crates.io), mixes a custom reference and an SPDX identifier. The
repository has `licenses/RSALv2.txt` and `licenses/SSPLv1.txt`, and a root
`LICENSE.txt` that is a "your choice of" notice:

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_disjunction.bzl", "license_disjunction")
load("@package_metadata//licenses/rules:license_kind.bzl", "license_kind")

license_disjunction(
    name = "license",  # LicenseRef-RSALv2 OR SSPL-1.0
    licenses = [":rsalv2", ":sspl_1_0"],
    text = "LICENSE.txt",  # covers what the files of the licenses do not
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

`SSPL-1.0` is an SPDX identifier, so its file can be checked against the SPDX
text. `RSALv2` has none, hence the `LicenseRef-`.

## Pitfalls

- Missing license files: crates can omit them from the package (`include` and
  `exclude` in `Cargo.toml`). Check the tarball, not the repository.
- Workspaces: a member can inherit `license.workspace = true`. The value is in
  the workspace `Cargo.toml`, and `cargo metadata` resolves it.
- `AND` and `OR` precedence: `AND` binds tighter than `OR`. Use nested targets
  for parentheses, as the expression would.
- The files of a crate may not match its declared license. The declaration is
  the author's claim, and is not verified by Cargo.
