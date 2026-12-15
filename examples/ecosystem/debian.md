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

## Pitfalls

- Old packages have a free-text `copyright` file, not DEP-5. Read it and compare
  the text with SPDX.
- `Files: *` is the default, and later stanzas override it for their files. A
  package under `A` with one directory under `B` is `A AND B`, not `A OR B`.
- Non-DFSG parts are removed in Debian (`Files-Excluded:` in zlib's file), so the
  Debian source is not identical to the upstream tarball.
