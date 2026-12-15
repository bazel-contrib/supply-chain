# Alpine packages (apk)

Status of the facts below: the `APKBUILD` `license` line of `zlib`, `busybox` and
`openssl`, the Alpine v3.25 `main` `APKINDEX` (6100 packages), and seven `.apk`
files (`zlib`, `busybox`, `openssl`, `musl`, `curl`, `ca-certificates-bundle`
and `bash`, listed with `tar`) were read. `apk` was not run. Statements marked
*(from memory)* were not checked.

## Where a package declares its license

The `license` variable of the `APKBUILD`, in the `aports` repository:

| Package | Declaration |
| :------ | :---------- |
| `zlib` | `license="Zlib"` |
| `busybox` | `license="GPL-2.0-only"` |
| `openssl` | `license="Apache-2.0"` |

These are SPDX identifiers. The built package records the value as
`license = Zlib` in its `.PKGINFO`, and the repository index (`APKINDEX`, field
`L:`) carries it too, so the license of every package of a repository can be
read from one file. In the v3.25 `main` index, every one of the 6100 packages has
an `L:`, and the values are SPDX expressions: 1421 use `AND`, 818 use `OR`, 199
use `WITH`, with parentheses where needed (for example `( Apache-2.0 OR MIT ) AND
CC0-1.0`). Some values are not valid SPDX identifiers, for example
`Public-Domain` and `UNLICENSE` (the SPDX identifier is `Unlicense`), so
translate them.

A single `APKBUILD` builds the main package and its `subpackages`
(`zlib-dev`, `zlib-static`, `zlib-doc`). Most share the `license` of the
`APKBUILD`, but not all: in the v3.25 `main` index, 59 subpackages have a
license that differs from their origin package (for example `cfdisk` is
`GPL-2.0-or-later` while its origin, `util-linux`, lists ten licenses joined by
`AND`). Read the `L:` of the package you ship, not of its origin.

None of the seven packages checked ships a license text. `zlib` 1.4-r0, for
instance, has only the signature, `.PKGINFO` and `usr/lib/libz.so.1.4`, and its
`zlib-doc` subpackage has none either. The text has to come from the upstream
source tarball listed in `source=`. Seven of 6100 is a small sample, so some
packages may differ.

## Introspecting a package

```sh
# From the aports source:
curl -sSL https://git.alpinelinux.org/aports/plain/main/<name>/APKBUILD | grep -n '^license\|^pkgver\|^source'

# From a built package (an .apk is a gzipped tar):
apk fetch --stdout <name> | tar -tzf - | grep -i 'licen\|copying'
apk info -L <name>                 # files of an installed package
apk info -a <name> | grep -i licen # metadata of an installed package
```

Unpack into an empty directory of its own and do not run anything from it.
Alpine repositories are `main`, `community` and `testing`, in `aports`.

## Mapping to targets

### `license="Zlib"`: zlib

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")

license(
    name = "license",
    kind = "@package_metadata//licenses/spdx:Zlib",
    text = "README",  # from the zlib source tarball, not the apk: the apk has no license file
)
```

zlib's notice is in the header of its source files and in its `README`.
Check which file the tarball has, and compare it with the SPDX text.

### An expression

```starlark
license_conjunction(
    name = "license",  # for license="GPL-2.0-only AND MIT"
    licenses = [":gpl", ":mit"],
)
```

Use `purl` type `apk`: `pkg:apk/alpine/zlib@<version>`.

## Pitfalls

- `license=` is the packager's declaration, checked by nobody against the
  files. Compare it with the source tarball.
- Alpine's source for `main` can bump versions fast, so pin the `aports` commit
  or the `.apk` checksum you read.
- A subpackage can have a different license from its origin package. Read the
  `L:` of the package itself.
