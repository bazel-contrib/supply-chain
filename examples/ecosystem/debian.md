# Debian packages

## Where the license is declared

`debian/copyright` in the source package, installed as
`/usr/share/doc/<package>/copyright`. Of 900 sampled packages, 837 use the
machine-readable format (DEP-5). zlib's file, which is the same in the source and in the `zlib1g` `.deb`:

```
Files: *
Copyright: 1995-2013 Jean-loup Gailly and Mark Adler
License: Zlib

Files: contrib/minizip/*
Copyright: 1998-2010 Gilles Vollant
           2007-2008 Even Rouault
           2009-2010 Mathias Svensson
License: Zlib

License: Zlib
 This software is provided 'as-is', without any express or implied
 warranty. ...
```

What the DEP-5 specification says:

- A `Files:` stanza gives patterns and the `License:` that covers them. More general
  stanzas come first and more specific ones override them.
- A stanza with only a `License:` field holds the full text for that short name.
- License names are case-insensitive and contain no spaces. In a combination, `or`
  separates licenses the user can choose from, and `and` separates licenses that must
  all be complied with.
- A trailing `+` means "or any later version": `GPL-1+`.
- An exception is written `with <keyword> exception`, for example
  `GPL-3+ with Autoconf exception`.
- The short names are not SPDX identifiers. `Expat` is MIT, and `public-domain` is the
  keyword for a work not subject to copyright.

This is the one ecosystem here where files map to license names by design.

## Inspecting a package

```sh
apt-get download <package>
dpkg-deb -x <package>_<version>.deb out/        # unpack into an empty directory
cat out/usr/share/doc/<package>/copyright
dpkg-deb -c <package>_<version>.deb             # list the files
```

The source copy is at
`https://sources.debian.org/data/main/<prefix>/<source>/<version>/debian/copyright`, where
the prefix is the first letter of the source name, or `lib` and the next letter for a
`lib*` source (`libn/libnet-dpap-client-perl`).
One source package builds several binary packages, so read the `debian/copyright` of the
source and check which files each binary package contains.

## Mapping to targets

Each `License:` name becomes a `license`, with its paragraph as `text`. A name that is
not an SPDX identifier needs a `license_kind` with a `LicenseRef-` identifier of your
own. `purl`: `pkg:deb/debian/zlib1g@<version>`.

### `License: Zlib`: zlib

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")

license(
    name = "license",
    kind = "@package_metadata//licenses/spdx:Zlib",
    text = "usr/share/doc/zlib1g/copyright",
)
```

### `Artistic or GPL-1+`: `libnet-dpap-client-perl` 0.26-4

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_disjunction.bzl", "license_disjunction")

license_disjunction(
    name = "license",  # Artistic or GPL-1+
    licenses = [":artistic", ":gpl_1_or_later"],
    text = "usr/share/doc/libnet-dpap-client-perl/copyright",
)

license(
    name = "artistic",
    kind = "@package_metadata//licenses/spdx:Artistic-1.0-Perl",
)

license(
    name = "gpl_1_or_later",
    kind = "@package_metadata//licenses/spdx:GPL-1.0-or-later",
)
```

The `copyright` file holds every license of the package, so it is the `text` of the
`license_disjunction`, the fallback of the licenses without a file of their own. Putting
it on each license would attach the whole file to each identifier. To attach only a
license's paragraph, extract it to a file of its own and use that as the `text` of the
license.

`Artistic` has no version, so compare the text in the file with the SPDX Artistic
licenses to pick the identifier.

### `GPL-3+ with Autoconf exception`: `drumgizmo`

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_exception.bzl", "license_exception")

license(
    name = "gpl_3_autoconf",
    exception = ":autoconf_exception",
    kind = "@package_metadata//licenses/spdx:GPL-3.0-or-later",
    text = "usr/share/doc/drumgizmo/copyright",
)

license_exception(
    name = "autoconf_exception",
    kind = "@package_metadata//licenses/spdx:autoconf-exception-generic-3.0",
)
```

The SPDX list has several Autoconf exceptions. Read the text to choose the one that
matches.

## Examples

From the `debian/copyright` of 900 random trixie source packages; 837 use DEP-5.

| Case | Example | Occurrences |
| :--- | :------ | ----------: |
| Single name | `openssl` 3.5.9 `Apache-2.0`; `gzip` 1.13 `GPL-3+` | |
| `or` | `libnet-dpap-client-perl` 0.26-4 `Artistic or GPL-1+` | 190 |
| `OR` (SPDX style) | `knewstuff` `GPL-2.0-only OR GPL-3.0-only OR LicenseRef-KDE-Accepted-GPL` | 15 |
| `and` | `libplacebo` `LGPL-2.1+ and Zlib` | 30 |
| `AND` (SPDX style) | `rustc-web` `CC-BY AND MIT` | 2 |
| `with` | `drumgizmo` `GPL-3+ with Autoconf exception`; `autoconf` 2.72-3.1 `GPL-2+ with Autoconf exception` | 14 |
| Parentheses | `rustc-web` `BSD-2-Clause and (Apache-2.0 or MIT)` | 3 |
| `LicenseRef-` | `knewstuff` `LicenseRef-KDE-Accepted-GPL` | 6 |
| Custom names | `bzip2` `BSD-variant`; `sqlite3` `public-domain`; `drumgizmo` `permissive-aclocal`; `libnet-amazon-s3-perl` `other` | 59 |
| Free-text `copyright` | `installation-report` | 63 |

Upper-case SPDX style and lower-case DEP-5 style both occur, sometimes in one file
(`rustc-web`), so a parser has to accept both.

## Caveats

- Older packages have a free-text `copyright` file. Read it and compare it with the
  SPDX text.
- Overlapping `Files:` stanzas override each other, so the stanzas split the files.
  How the licenses of different stanzas combine in the binary package is your decision.
- The Debian source is not always identical to the upstream tarball. zlib's file has a
  `Files-Excluded:` list of upstream files that were removed.
