# Go modules

## Where the license is declared

Nowhere. `go.mod` has no license directive; the `go.mod` of `joho/godotenv` v1.5.1 and
`cyphar/filepath-securejoin` v0.7.0 has only `module` and `go` lines. The license comes
from files in the module:

- License files at the root of the module. The Go modules reference adds a special case:
  when the `go` command builds the zip of a module that lives in a repository
  subdirectory and has no `LICENSE` next to its `go.mod`, it copies the `LICENSE` of the
  repository root if it exists at the same revision.
- Tags inside the files, for example `SPDX-License-Identifier: BSD-3-Clause AND MPL-2.0`
  at the top of a `COPYING.md`.

Tools match the text of those files against known licenses. [pkg.go.dev](https://pkg.go.dev)
shows what it detected on the `?tab=licenses` page of a module, GitHub shows a detected
license for a repository (`license.spdx_id` in its API), and
[`go-licenses`](https://github.com/google/go-licenses) reports the licenses of a package
and its dependencies. They can disagree, see the examples.

File names vary. Among the modules read: `LICENSE`, `LICENSE.txt`, `COPYING`, `LICENCE`
(`joho/godotenv`), `LICENSE.MIT` (`go-errors/errors`), `NOTICE`, and `LICENSE.BSD` plus
`LICENSE.MPL-2.0` (`cyphar/filepath-securejoin`). `golang.org/x/text` v0.14.0 has
`LICENSE` and `PATENTS`.

## Inspecting a module

```sh
go mod download -json github.com/joho/godotenv@v1.5.1     # Info, GoMod, Zip, Dir, Sum
ls "$(go mod download -json github.com/joho/godotenv@v1.5.1 | jq -r .Dir)"
```

Or fetch from a module proxy, which serves three files per version. `go env GOPROXY` is a
list (`https://proxy.golang.org,direct` by default), so use one proxy URL of it. The
proxy protocol writes each uppercase letter of the module path as `!` and the lowercase
letter, so `github.com/BurntSushi/toml` is `github.com/!burnt!sushi/toml`:

```sh
PROXY=https://proxy.golang.org
curl -sS $PROXY/github.com/joho/godotenv/@v/v1.5.1.info      # version, time, VCS origin
curl -sS $PROXY/github.com/joho/godotenv/@v/v1.5.1.mod       # go.mod
curl -sSo m.zip $PROXY/github.com/joho/godotenv/@v/v1.5.1.zip
unzip -Z1 m.zip | grep -i -E '(^|/)(licen[cs]e|copying|notice)[^/]*$'
```

For `godotenv` v1.5.1 that finds `LICENCE`, and for `filepath-securejoin` v0.7.0 it finds
`COPYING.md`, `LICENSE.BSD` and `LICENSE.MPL-2.0`. The zip has the files of the module at
that version, which is what you ship; prefer it to the repository. Unpack zips into an
empty directory.

## Mapping to targets

Nothing is declared, so the graph comes from reading the files and from a detector's
output. `purl`: `pkg:golang/github.com/joho/godotenv@v1.5.1`.

### One license file: `godotenv` v1.5.1

`LICENCE` is the MIT license, and pkg.go.dev reports `MIT`:

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")

license(
    name = "license",
    kind = "@package_metadata//licenses/spdx:MIT",
    text = "LICENCE",
)
```

### Several files and a tag: `filepath-securejoin` v0.7.0

`COPYING.md` starts with `SPDX-License-Identifier: BSD-3-Clause AND MPL-2.0` and says
each source file has a comment stating its license. `LICENSE.BSD` and `LICENSE.MPL-2.0`
hold the texts. pkg.go.dev reports `BSD-3-Clause, MPL-2.0` and GitHub reports
`NOASSERTION`:

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_conjunction.bzl", "license_conjunction")

license_conjunction(
    name = "license",  # BSD-3-Clause AND MPL-2.0, from the tag in COPYING.md
    licenses = [":bsd", ":mpl"],
    text = "COPYING.md",
)

license(name = "bsd", kind = "@package_metadata//licenses/spdx:BSD-3-Clause", text = "LICENSE.BSD")
license(name = "mpl", kind = "@package_metadata//licenses/spdx:MPL-2.0", text = "LICENSE.MPL-2.0")
```

`COPYING.md` itself says that the comment at the start of each file is the most accurate
license information, and that the document exists to work around a limitation of
pkg.go.dev's license checking. A module with several licenses is only as precise as
its files.

### `LICENSE` and `NOTICE`: Apache-2.0 projects

`aws/smithy-go` and `coreos/go-semver` have both. `NOTICE` is attribution, not a second
license, so use `LICENSE` as `text`.

## Examples

The 217 `github.com` modules listed in the `go.mod` of `kubernetes/kubernetes` and
`hashicorp/terraform`, with the license-like files at the root of each repository and
GitHub's detection. These are large, well-known projects.

| Case | Example | Modules |
| :--- | :------ | ------: |
| One license file | `BurntSushi/toml` (`COPYING`, `MIT`) | 192 |
| Different name | `joho/godotenv` `LICENCE`; `nu7hatch/gouuid` `COPYING` | 4 |
| Several files, a tag in one | `cyphar/filepath-securejoin` | 25 with two or more |
| `LICENSE` plus `NOTICE` | `aws/smithy-go`, `coreos/go-semver`, `agext/levenshtein` | 22 of the 25 |
| A platform-specific second file | `bgentry/speakeasy` `LICENSE`, `LICENSE_WINDOWS` | |
| GitHub cannot detect it | `dustin/go-humanize`: GitHub `NOASSERTION`, pkg.go.dev `MIT` | 14 (6%) |
| Detected license | MIT 92, Apache-2.0 66, MPL-2.0 26, BSD-3-Clause 13, BSD-2-Clause 5, ISC 1 | 203 |
| No license file at the root | - | 0 |

There is no field for an `OR` or a `WITH`. The only place for one is the text of a file.

## Caveats

- GitHub's detection is for the default branch of the repository, not for the module
  version. Use it to find candidates and read the files from the version's zip.
- Detectors split files that contain several license texts, and they disagree with each
  other (`go-humanize`, `filepath-securejoin`).
- A module can contain packages under other licenses in subdirectories, and can vendor
  third-party code. The root license does not describe those.
