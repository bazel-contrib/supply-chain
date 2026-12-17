# C and C++ (Conan)

## Where the license is declared

The `license` attribute of the recipe (`conanfile.py`). The Conan reference describes it
as the license of the packaged source code and binaries, not of the `conanfile.py`, as a
text string that "can contain several, comma separated licenses" and "any text", with SPDX
identifiers strongly recommended.

The ConanCenter guidelines say:

- A license that has an SPDX identifier uses the short identifier.
- A license text that matches none uses an SPDX expression with a `LicenseRef-` prefix
  and the library name, for example `LicenseRef-libfoo-public-domain`.
- If the text comes from a specific document, `DocumentRef-<filename>-` goes in front, for
  example `DocumentRef-README.md-LicenseRef-libfoo-public-domain`.

A recipe has its own license, which is not the library's. The `cern-root` recipe says in a
comment that the recipe is MIT and ROOT is `LGPL-2.1-or-later`.

The recipe also copies the license files into the package, under `licenses/`. The `zlib`
and `ada` recipes both call `copy(..., dst=os.path.join(self.package_folder, "licenses"))`,
and the published `zlib/1.3.1` package contains `licenses/LICENSE`. The `zlib` recipe
extracts that text from the header of the library.

Shapes of the attribute in 1945 ConanCenter recipes:

| Shape | Recipes | Example |
| :---- | ------: | :------ |
| A string with one identifier | 1734 | `7bitconf` `"MIT"` |
| A tuple | 111 | `ada` `("Apache-2.0", "MIT")` |
| A list | 15 | `concurrentqueue` `["BSD-2-Clause", "BSL-1.0"]` |
| Strings separated by commas, no parentheses | 50 | `avcpp` `"LGPL-2.1", "BSD-3-Clause"` |
| A string with spaces: an expression, or free text | 27 | `fast_float` `"Apache-2.0 OR MIT OR BSL-1.0"`; `pffft` `"BSD-like (FFTPACK license)"` |

A tuple or a list does not say `AND` or `OR`. For `ada` it is a choice, and for `7zip`,
`("LGPL-2.1-or-later", "BSD-3-Clause", "Unrar")`, the licenses apply to different code.
Read the project.

## Inspecting a package

```sh
# The recipe, without Conan:
curl -sSL https://raw.githubusercontent.com/conan-io/conan-center-index/master/recipes/<name>/all/conanfile.py | grep -n 'license'

# With Conan 2, the attribute of a recipe:
conan inspect <directory with conanfile.py> --format=json | jq .license      # ["Apache-2.0","MIT"]

# The license of a package and of its dependencies:
conan graph info --requires=zlib/1.3.1 --format=json | jq '.graph.nodes[] | {ref, license}'

# The license files of a downloaded package. Pick a package ID of the reference:
conan list "zlib/1.3.1:*" -r conancenter --format=json \
  | jq -r '.conancenter["zlib/1.3.1"].revisions | to_entries[0].value.packages | keys[0]'
conan download zlib/1.3.1:<package_id> -r conancenter
ls "$(conan cache path zlib/1.3.1:<package_id>)/licenses"                    # LICENSE
```

`conan inspect` prints a tuple as a list. The `all/` folder of a recipe has one
`conanfile.py` for many versions, and a recipe can set `self.license` in code (the
guidelines show one that changes at version 2.0), so the line in the file is not always
the answer for a given version. Prefer `conan graph info`, which reports what the
recipe resolves to.

## Mapping to targets

`purl`: `pkg:conan/zlib@1.3.1`. A string is parsed as an SPDX expression. A tuple or a
list is a conjunction or a disjunction that you decide on by reading the project. The
texts are the files in the package's `licenses/` folder.

### One identifier: `zlib` 1.3.1

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")

license(
    name = "license",
    kind = "@package_metadata//licenses/spdx:Zlib",
    text = "licenses/LICENSE",
)
```

### A tuple that is a choice: `ada`

The upstream project has `LICENSE-APACHE` and `LICENSE-MIT`, and the recipe copies
`LICENSE*`:

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_disjunction.bzl", "license_disjunction")

license_disjunction(
    name = "license",  # Apache-2.0 OR MIT
    licenses = [":apache", ":mit"],
)

license(name = "apache", kind = "@package_metadata//licenses/spdx:Apache-2.0", text = "licenses/LICENSE-APACHE")
license(name = "mit", kind = "@package_metadata//licenses/spdx:MIT", text = "licenses/LICENSE-MIT")
```

### A custom reference: `gli`

`LicenseRef-HappyBunny OR MIT`:

```starlark
load("@package_metadata//licenses/rules:license_kind.bzl", "license_kind")

license_kind(
    name = "happy_bunny_kind",
    full_name = "The Happy Bunny License",
    identifier = "LicenseRef-HappyBunny",
)
```

Then a `license_disjunction` of a `license` on `:happy_bunny_kind` and a `license` on
`MIT`, as in [rust.md](rust.md).

### A document reference: `libmagic`

`"DocumentRef-COPYING:LicenseRef-BSD-2-Clause-File"` is the SPDX 2.x syntax for a license
defined in another document. Treat the part after the colon as a custom `LicenseRef-`
and the `COPYING` file as its `text`.

## Examples

From the 1945 recipes whose `all/conanfile.py` was read.

| Case | Example | Recipes |
| :--- | :------ | ------: |
| Single identifier | `7bitconf` `MIT` | 1734 |
| Tuple | `ada` `("Apache-2.0", "MIT")`; `7zip` has three | 111 |
| List | `concurrentqueue` `["BSD-2-Clause", "BSL-1.0"]` | 15 |
| `OR` | `fast_float` `Apache-2.0 OR MIT OR BSL-1.0` | 8 |
| `AND` | `kleidiai` `Apache-2.0 AND BSD-3-Clause`; `librats` has four | 5 |
| `WITH` | `dqlite` `LGPL-3.0-only WITH LGPL-3.0-linking-exception`; `ctre` `Apache-2.0 WITH LLVM-exception` | 15 |
| `WITH` and `OR` | `blake3` `CC0-1.0 OR Apache-2.0 OR Apache-2.0 WITH LLVM-exception` | |
| Parentheses | `jhtrace-uni-algo` `(Unlicense OR MIT) AND Unicode-3.0`; `dbus` `(AFL-2.1 OR GPL-2.0-or-later) AND DocumentRef-COPYING` | |
| `LicenseRef-` | `gli` `LicenseRef-HappyBunny OR MIT`; `fft` `LicenseRef-LICENSE` | 33 |
| `DocumentRef-` | `libmagic`; `easylzma` `DocumentRef-README:LicenseRef-PublicDomain-WITH-Attribution` | |
| Free text or a URL | `zulu-openjdk` (a terms-of-use URL); `pffft` `BSD-like (FFTPACK license)`; `geotrans` `NGA GEOTRANS ToS (...)` | |
| Not valid SPDX | `argon2` `"Apache 2.0", "CC0-1.0"` (`Apache 2.0` is not an identifier) | |

Some recipes keep a trailing comment after the value (`restbed` writes
`"AGPL-3.0-or-later", "LicenseRef-CPL"  # Corvusoft Permissive License (CPL)`), so a
parser that reads the line has to cope with it.

## Caveats

- Parse the recipe with Python's AST, not a regular expression. The attribute can be a
  string, a tuple, a list, or the result of code.
- The attribute is a claim by the recipe's authors and is not checked against the files.
  Read the `licenses/` folder.
- A package can vendor code under other licenses that the attribute does not mention.
- `DocumentRef-` and `LicenseRef-` values are not on the SPDX list and need a
  `license_kind` of your own.
