# Debian packages

Status of the facts below: the `zlib1g` 1.3.dfsg+really1.3.1-1+deb13u1 `.deb`
was downloaded and unpacked (with `ar` and `tar`, since `dpkg` was not run), and
its installed `copyright` was read. Statements marked *(from memory)* were not
checked.

## Where a package declares its license

`debian/copyright` in the source package, installed as
`/usr/share/doc/<package>/copyright` (verified: `usr/share/doc/zlib1g/copyright`
is in the `.deb`, with the same stanzas as the source). Most packages use the machine-readable
DEP-5 format (`Format: .../copyright-format/1.0/`). zlib's file looks like this:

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

- `Files:` stanzas give a glob pattern and the `License:` that covers it.
- A standalone `License: <name>` paragraph carries the **full text** for that
  name. This is the one ecosystem here where a file maps to a license name by
  design.
- `License:` can be an expression with `or` and `and`, and `+` means or-later
  *(from memory)*.
- The names are DEP-5 short names, **not always SPDX** *(from memory)*: `Expat`
  is MIT, `GPL-2+` is `GPL-2.0-or-later`, and `Zlib` is the same as SPDX. Translate
  them.

## Introspecting a package

```sh
apt-get download <package>                       # the .deb, without installing
dpkg-deb -x <package>_<version>.deb out/         # unpack into an empty directory
cat out/usr/share/doc/<package>/copyright
dpkg-deb -I <package>_<version>.deb              # control metadata
```

The source copy is at
`https://sources.debian.org/data/main/<letter>/<source>/<version>/debian/copyright`.
A source package builds several binary packages, so look at the
`debian/copyright` of the **source** and at which files each binary package
contains (`dpkg -c <deb>`).

## Mapping to targets

Each `License:` name becomes a `license`, with its paragraph (copied to a file)
as `text`. A `Files:` stanza that has an expression becomes a
`license_conjunction` or `license_disjunction`.

### `License: Zlib`: zlib

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")

license(
    name = "license",
    kind = "@package_metadata//licenses/spdx:Zlib",
    text = "copyright",  # the file installed in /usr/share/doc/zlib1g/
)
```

### A package with several licenses

The illustration below is constructed, not a real package. Suppose
`debian/copyright` has `Files: *` under `LGPL-2.1+` and `Files: src/crypto/*`
under `Expat`. They are different parts of the code, so they are not a choice.
Use the stanza that covers the whole binary as the root and the others as
`and` terms, or declare one `package_metadata` per part if the parts ship in
different binary packages:

```starlark
license_conjunction(
    name = "license",  # LGPL-2.1-or-later AND MIT
    licenses = [":lgpl", ":mit"],
)

license(
    name = "lgpl",
    kind = "@package_metadata//licenses/spdx:LGPL-2.1-or-later",
    text = "copyright",
)

license(
    name = "mit",
    kind = "@package_metadata//licenses/spdx:MIT",
    text = "copyright",
)
```

Use `purl` type `deb`: `pkg:deb/debian/zlib1g@<version>`.

## Examples by case

Found in the `debian/copyright` of 900 random source packages of trixie, read
from `sources.debian.org` on 2026-12-14. 837 of them use the machine-readable
format, and 63 are free text (for example `installation-report`).

| Case | Example | Found |
| :--- | :------ | :---- |
| Single name | `openssl` 3.5.9 `Apache-2.0`; `gzip` 1.13 `GPL-3+` | most |
| `or` (lower case, DEP-5) | `libnet-dpap-client-perl` 0.26-4 `Artistic or GPL-1+` | 190 |
| `OR` (upper case, SPDX style) | `knewstuff` `GPL-2.0-only OR GPL-3.0-only OR LicenseRef-KDE-Accepted-GPL` | 15 |
| `and` | `libplacebo` `LGPL-2.1+ and Zlib` | 30 |
| `AND` (upper case) | `rustc-web` `CC-BY AND MIT` | 2 |
| `with` exception | `drumgizmo` `GPL-3+ with Autoconf exception`; `autoconf` 2.72-3.1 `GPL-2+ with Autoconf exception` | 14 |
| Parentheses | `rustc-web` `Apache-2.0 with LLVM exception and (Apache-2.0 or MIT)` | 3 |
| `LicenseRef-` | `knewstuff` `LicenseRef-KDE-Accepted-GPL` | 6 |
| Custom names | `bzip2` `BSD-variant`; `sqlite3` `public-domain`; `drumgizmo` `permissive-aclocal`; `libnet-amazon-s3-perl` `other` | 59 |
| Free-text `copyright` | `installation-report` | 63 |

Both upper-case SPDX style and lower-case DEP-5 style occur, sometimes in the
same file (`rustc-web`), so a parser must accept both.

`Artistic or GPL-1+` of `libnet-dpap-client-perl`, with `GPL-1+` as the
`or-later` identifier:

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_disjunction.bzl", "license_disjunction")

license_disjunction(
    name = "license",  # Artistic or GPL-1+
    licenses = [":artistic", ":gpl_1_or_later"],
)

license(
    name = "artistic",
    kind = "@package_metadata//licenses/spdx:Artistic-1.0-Perl",  # check the text: "Artistic" is ambiguous in DEP-5
    text = "copyright",
)

license(
    name = "gpl_1_or_later",
    kind = "@package_metadata//licenses/spdx:GPL-1.0-or-later",
    text = "copyright",
)
```

`GPL-3+ with Autoconf exception` of `drumgizmo`:

```starlark
license(
    name = "gpl_3_autoconf",
    exception = ":autoconf_exception",
    kind = "@package_metadata//licenses/spdx:GPL-3.0-or-later",
    text = "copyright",
)

license_exception(
    name = "autoconf_exception",
    kind = "@package_metadata//licenses/spdx:autoconf-exception-generic-3.0",  # check which variant
    text = "copyright",
)
```

For the names that are not SPDX (`BSD-variant`, `public-domain`, `other`),
declare a `license_kind` with a `LicenseRef-` identifier of your own, and use the
`License:` paragraph as `text`.

## Pitfalls

- Old packages have a free-text `copyright` file, not DEP-5. Read it and compare
  the text with SPDX.
- `Files: *` is the default, and later stanzas override it for their files. A
  package under `A` with one directory under `B` is `A AND B`, not `A OR B`.
- Non-DFSG parts are removed in Debian (`Files-Excluded:` in zlib's file), so the
  Debian source is not identical to the upstream tarball.
