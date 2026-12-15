# Go modules

Status of the facts below: the module zips of `github.com/cyphar/filepath-securejoin`
v0.7.0 and `github.com/joho/godotenv` v1.5.1 were downloaded from a Go module proxy
and listed. License files and GitHub's detection were read for 217 modules
(2026-12-14). pkg.go.dev was read for three modules. `go` itself was not run.
Statements marked *(from memory)* were not checked.

## Where a module declares its license

**Nowhere.** `go.mod` has no license directive. The `go.mod` of the two modules
downloaded has only the `module` and `go` lines. Every license decision comes from
the files in the module:

- License files at the root of the module (and in subdirectories, where
  different packages can have different ones *(from memory: pkg.go.dev lists
  licenses per package)*).
- Tags inside the files, for example a line
  `SPDX-License-Identifier: BSD-3-Clause AND MPL-2.0` in a `COPYING.md`.

Tools match the text of the files against known licenses:

- [pkg.go.dev](https://pkg.go.dev) shows the licenses it detected on the
  `?tab=licenses` page of a module.
- GitHub shows a detected license for a repository (`license.spdx_id` in its API).
  It looks at the default branch of the repository and not at a module version.
- `go-licenses` *(from memory)* is a command line tool that does the same for the
  dependencies of a module.

They can disagree, see the examples.

File names vary. Among the 217 modules: `LICENSE`, `LICENSE.txt`, `COPYING`,
`LICENCE` (`joho/godotenv`), `LICENSE.MIT` (`go-errors/errors`), `NOTICE`,
`LICENSE.BSD` and `LICENSE.MPL-2.0` (`cyphar/filepath-securejoin`).

## Introspecting a module

Go modules are served by a module proxy (`GOPROXY`), with three files per version:

```sh
P=<your proxy>   # for example the one in `go env GOPROXY`
M=github.com/joho/godotenv; V=v1.5.1
curl -sS $P/$M/@v/$V.info        # version, time, VCS origin
curl -sS $P/$M/@v/$V.mod         # go.mod, with no license directive
curl -sS -o m.zip $P/$M/@v/$V.zip
unzip -Z1 m.zip | grep -i -E '(^|/)(licen[cs]e|copying|notice)[^/]*$'
```

For `godotenv` v1.5.1 that gives `LICENCE`, and for `filepath-securejoin` v0.7.0
it gives `COPYING.md`, `LICENSE.BSD` and `LICENSE.MPL-2.0`. The zip has the files
of the module at the version, which is what you ship. Prefer it to the
repository.

With the Go tool *(from memory)*: `go mod download -json <module>@<version>`
prints the directory with the files, and `go list -m all` lists the dependencies.
Unpack zips into an empty directory of their own.

## Mapping to targets

With nothing declared, the graph is the result of reading the files and a
detector's output.

### One license file: `godotenv` v1.5.1

`LICENCE` is the MIT license. pkg.go.dev reports `MIT` for the module.

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")

license(
    name = "license",
    kind = "@package_metadata//licenses/spdx:MIT",
    text = "LICENCE",
)
```

### Several files, with a tag: `filepath-securejoin` v0.7.0

`COPYING.md` begins `SPDX-License-Identifier: BSD-3-Clause AND MPL-2.0`, says that
each file has a comment with its license, and `LICENSE.BSD` and
`LICENSE.MPL-2.0` hold the texts. pkg.go.dev reports `BSD-3-Clause, MPL-2.0`. GitHub
reports `NOASSERTION`.

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_conjunction.bzl", "license_conjunction")

license_conjunction(
    name = "license",  # BSD-3-Clause AND MPL-2.0, from the SPDX tag of COPYING.md
    licenses = [":bsd", ":mpl"],
    text = "COPYING.md",
)

license(name = "bsd", kind = "@package_metadata//licenses/spdx:BSD-3-Clause", text = "LICENSE.BSD")
license(name = "mpl", kind = "@package_metadata//licenses/spdx:MPL-2.0", text = "LICENSE.MPL-2.0")
```

The document itself says that "the only purpose of this document is to work around
a known technical limitation of pkg.go.dev's license checking tool". For this
module the per-file comments are the authority, so a module with several licenses
is only as precise as its files.

### `LICENSE` and `NOTICE`: Apache-2.0 projects

`aws/smithy-go` and `coreos/go-semver` have `LICENSE` and `NOTICE`. `NOTICE` is
not a second license. Use `LICENSE` as `text`, and keep `NOTICE` for attribution.

## Examples by case

Found by reading the license-like files at the root of 217 modules and GitHub's
detection for them. They are the `github.com` modules listed in the `go.mod` of
`kubernetes/kubernetes` and `hashicorp/terraform`, so they lean towards large,
well-known projects.

| Case | Example | Found |
| :--- | :------ | :---- |
| One license file, GitHub and pkg.go.dev agree | `BurntSushi/toml` (`COPYING`, `MIT`) | 192 modules have exactly one license-like file |
| Spelling differs | `joho/godotenv` `LICENCE`; `nu7hatch/gouuid` `COPYING` | 4 with a name other than `LICENSE*` |
| Several files, an SPDX tag in one | `cyphar/filepath-securejoin` `COPYING.md`, `LICENSE.BSD`, `LICENSE.MPL-2.0` | 25 with two or more |
| `LICENSE` plus `NOTICE` | `aws/smithy-go`, `coreos/go-semver`, `agext/levenshtein` | most of the 25 |
| One of two files covers a platform | `bgentry/speakeasy` `LICENSE`, `LICENSE_WINDOWS` | |
| Detection fails on GitHub, works elsewhere | `dustin/go-humanize` GitHub `NOASSERTION`, pkg.go.dev `MIT` | 14 of 217 are `NOASSERTION` on GitHub (6%) |
| Detected single license | MIT 92, Apache-2.0 66, MPL-2.0 26, BSD-3-Clause 13, BSD-2-Clause 5, ISC 1 | 203 |
| No license file at the root | none in the sample | 0 |

No module in the sample declares an expression with `OR` or `WITH`, because there
is nowhere to put one except a file's own text. A module with no license file at
the root was not found, which says more about the sample (well-known projects)
than about Go.

## Pitfalls

- GitHub's detection is for the repository's default branch and ignores the
  module version, so use it only to find candidates. Read the files from the
  version's zip.
- Detectors split a license file that contains several license texts, and they
  disagree with each other (see `go-humanize`, `filepath-securejoin`).
- A module can contain packages under other licenses in subdirectories, and can
  vendor third-party code. The root license does not describe them.
- Modules that use the standard library and `golang.org/x` carry their own
  `LICENSE` and `PATENTS` files *(from memory)*.
