# C and C++ (Conan)

Status of the facts below: the `license` line of 1945 ConanCenter recipes was
read from the `conan-center-index` repository on GitHub (2026-12-14), the
recipe guidelines and the Conan reference were read, and the `zlib` and `ada`
recipes were read in full. `conan` itself was not run. Statements marked *(from
memory)* were not checked.

## Where a package declares its license

The `license` attribute of the recipe (`conanfile.py`). The Conan reference
describes it as the license "of the target source code and binaries, i.e. the
code that is being packaged, not the conanfile.py itself", as a text string that
"can contain several, comma separated licenses" and "can contain any text", with
SPDX identifiers "strongly recommended".

The ConanCenter guidelines say:

- A license with an SPDX identifier uses the short identifier.
- A license that does not match one uses an SPDX expression with a `LicenseRef-`
  prefix followed by the library name, for example `LicenseRef-libfoo-public-domain`.
- If the license text comes from a specific document, `DocumentRef-<filename>-`
  goes in front of it, for example `DocumentRef-README.md-LicenseRef-libfoo-public-domain`.

The recipe also copies the license files into the package. Both recipes read
(`zlib`, `ada`) call `copy(...)` with `dst=os.path.join(self.package_folder,
"licenses")`, so the texts are in a `licenses/` folder of the package.

A recipe has its own license, which is not the license of the library. For
example, the `cern-root` recipe says in a comment that the recipe is MIT and
ROOT is LGPL-2.1-or-later.

Shapes in the 1945 recipes read:

| Shape | Count | Example |
| :---- | :---- | :------ |
| A string with one identifier | 1734 | `7bitconf` `"MIT"` |
| A tuple | 111 | `ada` `("Apache-2.0", "MIT")` |
| A list | 15 | `concurrentqueue` `["BSD-2-Clause", "BSL-1.0"]` |
| An implicit tuple (strings separated by commas, no parentheses) | 50 | `avcpp` `"LGPL-2.1", "BSD-3-Clause"` |
| A string with spaces: an SPDX expression, or free text | 27 | `fast_float` `"Apache-2.0 OR MIT OR BSL-1.0"`; `pffft` `"BSD-like (FFTPACK license)"` |

A tuple or a list does not say `AND` or `OR`. The Conan reference only says
"several". In `ada` it is a choice (the project is dual-licensed under both), and
in `7zip`, `("LGPL-2.1-or-later", "BSD-3-Clause", "Unrar")`, the parts apply to
different code. Read the project.

## Introspecting a package

```sh
# The recipe, without Conan:
curl -sSL https://raw.githubusercontent.com/conan-io/conan-center-index/master/recipes/<name>/all/conanfile.py | grep -n -A1 'license'

# With Conan 2 (not run here) *(from memory)*:
conan inspect <path to the recipe>                    # attributes, including license
conan graph info --requires=<name>/<version> --format=json | jq '.graph.nodes[] | {ref, license}'
conan cache path <name>/<version>:<package_id>        # then look in licenses/ of the package
```

The `licenses/` folder of the package holds the texts. The `all/` folder of a
recipe has one `conanfile.py` for many versions, and a recipe can compute
`self.license` in code (the guidelines show one that changes at version 2.0), so
the line of the file is not always the answer for a given version.

42 of the 1987 recipes have no `all/conanfile.py`, and were not read.

## Mapping to targets

There is no Bazel integration yet, so these are shapes, not tested code. A
string is parsed as an SPDX expression. A tuple or list is a conjunction or a
disjunction that you decide on by reading the project. Use the files of the
package's `licenses/` folder as `text`.

### One identifier: `zlib`

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")

license(
    name = "license",
    kind = "@package_metadata//licenses/spdx:Zlib",
    text = "licenses/LICENSE",
)
```

### A tuple that is a choice: `ada` `("Apache-2.0", "MIT")`

```starlark
load("@package_metadata//licenses/rules:license_disjunction.bzl", "license_disjunction")

license_disjunction(
    name = "license",  # Apache-2.0 OR MIT, decided by reading the project
    licenses = [":apache", ":mit"],
)

license(name = "apache", kind = "@package_metadata//licenses/spdx:Apache-2.0", text = "licenses/LICENSE.apache")
license(name = "mit", kind = "@package_metadata//licenses/spdx:MIT", text = "licenses/LICENSE.mit")
```

The file names are placeholders. The recipe copies `LICENSE*` and the real names
are in the package.

### An expression with a custom reference: `gli` `LicenseRef-HappyBunny OR MIT`

```starlark
load("@package_metadata//licenses/rules:license_kind.bzl", "license_kind")

license_kind(
    name = "happy_bunny_kind",
    full_name = "The Happy Bunny License",
    identifier = "LicenseRef-HappyBunny",
)
```

then a `license_disjunction` of a `license` on `:happy_bunny_kind` and a `license`
on `MIT`, as in [rust.md](rust.md).

### A reference to a document: `libmagic`

`"DocumentRef-COPYING:LicenseRef-BSD-2-Clause-File"` is SPDX 2.x's syntax for a
license defined in another document. Treat the part after the colon as a custom
`LicenseRef-` and the `COPYING` file as its `text`.

## Examples by case

Found in the 1945 recipes read, on 2026-12-14.

| Case | Example | Found |
| :--- | :------ | :---- |
| Single SPDX id | `7bitconf` `MIT` | 1734 |
| Tuple | `ada` `("Apache-2.0", "MIT")`; `7zip` has three | 111 |
| List | `concurrentqueue` `["BSD-2-Clause", "BSL-1.0"]` | 15 |
| `OR` | `fast_float` `Apache-2.0 OR MIT OR BSL-1.0` | 8 |
| `AND` | `kleidiai` `Apache-2.0 AND BSD-3-Clause`; `librats` has four | 5 |
| `WITH` exception | `dqlite` `LGPL-3.0-only WITH LGPL-3.0-linking-exception`; `ctre` `Apache-2.0 WITH LLVM-exception` | 15 |
| `WITH` and `OR` | `blake3` `CC0-1.0 OR Apache-2.0 OR Apache-2.0 WITH LLVM-exception` | |
| Parentheses | `jhtrace-uni-algo` `(Unlicense OR MIT) AND Unicode-3.0`; `dbus` `(AFL-2.1 OR GPL-2.0-or-later) AND DocumentRef-COPYING` | |
| `LicenseRef-` | `gli` `LicenseRef-HappyBunny OR MIT`; `fft` `LicenseRef-LICENSE` | 33 |
| `DocumentRef-` | `libmagic` `DocumentRef-COPYING:LicenseRef-BSD-2-Clause-File`; `easylzma` `DocumentRef-README:LicenseRef-PublicDomain-WITH-Attribution` | |
| Free text or a URL | `zulu-openjdk` a terms-of-use URL; `pffft` `BSD-like (FFTPACK license)`; `geotrans` `NGA GEOTRANS ToS (...)` | |
| Not valid SPDX | `argon2` `"Apache 2.0", "CC0-1.0"` (`Apache 2.0` is not an identifier) | |

Several values are not in the guidelines' format. `restbed` writes
`"AGPL-3.0-or-later", "LicenseRef-CPL"`, with a comment explaining the custom
license. Some recipes keep a comment after the value, so a parser reading the line
must strip it.

## Pitfalls

- Parse with Python's AST, not a regular expression. The attribute can be a
  string, a tuple, a list, or the result of code.
- The `license` of a recipe is a claim of the recipe's authors, not checked
  against the files. Read the `licenses/` folder.
- A package can vendor code under other licenses that the one attribute does not
  mention.
- `DocumentRef-` and `LicenseRef-` are not on the SPDX list. They need a
  `license_kind` of your own.
