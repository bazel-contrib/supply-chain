# Alpine packages (apk)

## Where the license is declared

The `license` variable of the package's `APKBUILD` in `aports`. It holds SPDX
identifiers or expressions:

| Package | `license` |
| :------ | :-------- |
| `zlib` | `Zlib` |
| `busybox` | `GPL-2.0-only` |
| `openssl` | `Apache-2.0` |

The built package records it as `license = ...` in its `.PKGINFO`, and the repository
index (`APKINDEX`, field `L:`) carries it too, so one file gives the license of every
package of a repository. In the v3.25 `main` index all 6100 packages have an `L:`. Of
those, 1421 use `AND`, 818 use `OR` and 199 use `WITH`, with parentheses where needed
(`( Apache-2.0 OR MIT ) AND CC0-1.0`, spaces included). Some values are not valid SPDX,
for example `Public-Domain`, `custom` and `UNLICENSE` (the SPDX identifier is
`Unlicense`).

One `APKBUILD` builds the main package and its subpackages (`-dev`, `-doc`, `-static`).
Most share the license, but 59 subpackages in `main` differ from their origin: `cfdisk`
is `GPL-2.0-or-later` while its origin, `util-linux`, lists ten licenses joined by
`AND`. Read the `L:` of the package you ship.

None of `zlib`, `busybox`, `openssl`, `musl`, `curl`, `ca-certificates-bundle` or
`bash` ships a license text: `zlib` 1.4-r0 has only the signature,
`.PKGINFO` and `usr/lib/libz.so.1.4`, and its `zlib-doc` subpackage has none. The text
has to come from the upstream source tarball listed in `source=`.

## Inspecting a package

```sh
# From the aports source:
curl -sSL https://git.alpinelinux.org/aports/plain/main/<name>/APKBUILD | grep -n '^license\|^pkgver\|^source'

# From a repository index (all packages):
curl -sSLO <mirror>/v3.25/main/x86_64/APKINDEX.tar.gz && tar -xzf APKINDEX.tar.gz APKINDEX

# From a package (an .apk is a gzipped tar):
tar -tzf zlib-1.4-r0.apk
apk info --license <name>          # licenses of an installed package
apk info -L <name>                 # files of an installed package
apk fetch --stdout <name> | tar -tzf -
```

Unpack it into an empty directory and do not run anything from them.

An Alpine image also carries the data: `lib/apk/db/installed` lists each installed
package with a `P:` (name) and an `L:` (license) line.

## Mapping to targets

`purl`: `pkg:apk/alpine/zlib@1.4-r0`.

### `Zlib`: zlib

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")

license(
    name = "license",
    kind = "@package_metadata//licenses/spdx:Zlib",
    text = "LICENSE",  # from the zlib-1.4 source tarball; the apk has no license file
)
```

### `( Apache-2.0 OR MIT ) AND CC0-1.0`: `ada`

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_conjunction.bzl", "license_conjunction")
load("@package_metadata//licenses/rules:license_disjunction.bzl", "license_disjunction")

license_conjunction(
    name = "license",
    licenses = [":apache_or_mit", ":cc0"],
)

license_disjunction(
    name = "apache_or_mit",
    licenses = [":apache", ":mit"],
)

license(name = "apache", kind = "@package_metadata//licenses/spdx:Apache-2.0")
license(name = "mit", kind = "@package_metadata//licenses/spdx:MIT")
license(name = "cc0", kind = "@package_metadata//licenses/spdx:CC0-1.0")
```

No `text` because the `.apk` ships none. Take the texts from the source tarball, or
leave them to the SPDX list.

### A custom reference: `docbook-xsl`

Alpine already writes `LicenseRef-DMIT`:

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_kind.bzl", "license_kind")

license_kind(
    name = "dmit_kind",
    full_name = "DocBook XSL license (DMIT)",
    identifier = "LicenseRef-DMIT",
)

license(
    name = "license",
    kind = ":dmit_kind",
)
```

The `.apk` has no license text. Add `text` from the upstream source tarball.

For `custom`, which is not a valid identifier, declare a `license_kind` with a
`LicenseRef-` of your own and read the upstream source for the text.

## Examples

From the v3.25 `main` index (6100 packages). Counts are index entries, so subpackages
count too.

| Case | Example | Entries |
| :--- | :------ | ------: |
| Single identifier | `zlib` `Zlib`; `abseil-cpp` `Apache-2.0` | |
| `OR` | `argon2` `Apache-2.0 OR CC0-1.0` | 818 |
| `AND` | `acl` `LGPL-2.1-or-later AND GPL-2.0-or-later` | 1421 |
| `WITH` | `asterisk` `GPL-2.0-only WITH Asterisk-linking-protocols-exception` | 199 |
| Parentheses | `ada` `( Apache-2.0 OR MIT ) AND CC0-1.0`; `cargo` `(Apache-2.0 OR MIT) AND UNLICENSE` | |
| `LicenseRef-` | `docbook-xsl` `LicenseRef-DMIT`; `libxkbcommon` `MIT AND MIT-open-group AND HPND AND HPND-sell-variant AND LicenseRef-digital-equipment-corporation` | 11 |
| `custom` | `amd-ucode` `custom`; `aom` `BSD-2-Clause AND custom` | 199 |
| `Public-Domain` | `agetty` | 60 |

## Caveats

- `license=` is the packager's declaration and is not checked against the files.
- Pin the `aports` commit or the checksum of the `.apk` you read.
