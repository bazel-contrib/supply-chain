# Alpine packages (apk)

Status of the facts below: the `APKBUILD` `license` line of `zlib`, `busybox` and
`openssl`, the Alpine v3.25 `APKINDEX`, and the `zlib` 1.4-r0 `.apk` (downloaded
and unpacked with `tar`) were read. `apk` was not run. Statements marked *(from
memory)* were not checked.

## Where a package declares its license

The `license` variable of the `APKBUILD`, in the `aports` repository:

| Package | Declaration |
| :------ | :---------- |
| `zlib` | `license="Zlib"` |
| `busybox` | `license="GPL-2.0-only"` |
| `openssl` | `license="Apache-2.0"` |

These are SPDX identifiers. A package with several licenses writes an SPDX
expression *(from memory: with `AND` and `OR`)*. Verified: the built package
records it as `license = Zlib` in its `.PKGINFO`, and the repository index
(`APKINDEX`, field `L:`) carries it too (`zlib` `Zlib`, `busybox`
`GPL-2.0-only`, `openssl` `Apache-2.0` in v3.25), so the license of every
package of a repository can be read from one file.

A single `APKBUILD` builds the main package and its `subpackages`
(`zlib-dev`, `zlib-static`, `zlib-doc`). They share the `license` of the
`APKBUILD` unless a subpackage function overrides it *(from memory)*.

The `zlib` 1.4-r0 package ships **no license text**: besides the signature and
`.PKGINFO`, its only file is `usr/lib/libz.so.1.4`. Its `zlib-doc` subpackage
has none either. The text has to come from the upstream source tarball listed in
`source=`. I did not check other packages, so some may differ.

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
- Do not assume a subpackage has a different license from its main package, or
  that it has the same. Read the `APKBUILD`.
