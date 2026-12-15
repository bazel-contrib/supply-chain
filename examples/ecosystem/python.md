# Python (PyPI)

Status of the facts below: `packaging` 25.0 and 26.4 wheels were downloaded from
PyPI through the organization's Artifactory and read. `pip` and build tools were
not run. Statements marked *(from memory)* were not checked.

## Where a distribution declares its license

[PEP 639](https://peps.python.org/pep-0639/) *(from memory: the PEP that
defines this)* adds two things to the core metadata, written by build backends
from `pyproject.toml`:

| `pyproject.toml` | Core metadata (`METADATA`) | Meaning |
| :--------------- | :------------------------- | :------ |
| `license = "<SPDX expression>"` | `License-Expression:` | An SPDX license expression. |
| `license-files = ["LICEN[CS]E*", ...]` | `License-File:` (one per file) | Globs of the files with the license texts. |

The files are copied into the wheel under `<name>-<version>.dist-info/licenses/`.

The older declarations are the free-text `License:` field and
`Classifier: License :: OSI Approved :: ...`. Neither is an SPDX expression, so
they need the manual translation that Maven needs.

Real example, `packaging`. The 25.0 wheel has the old form: only classifiers
(`License :: OSI Approved :: Apache Software License` and `... :: BSD License`),
plus `License-File:` lines. The 26.4 wheel has the new one (`Metadata-Version: 2.5`):

```
License-Expression: Apache-2.0 OR BSD-2-Clause
License-File: LICENSE
License-File: LICENSE.APACHE
License-File: LICENSE.BSD
```

and `packaging-26.4.dist-info/licenses/` holds those three files. Like every other
ecosystem here, `License-File` does not say which file is for which identifier.
The names help (`LICENSE.APACHE`, `LICENSE.BSD`), but they are a convention. The
`LICENSE` file says it explicitly: "made available under the terms of *either* of
the licenses found in LICENSE.APACHE or LICENSE.BSD". Read that kind of file.

## Introspecting a distribution

A wheel is a zip file, an sdist is a gzipped tar:

```sh
pip download packaging==26.4 --no-deps --only-binary :all: -d dl/   # the wheel
shasum -a 256 dl/packaging-26.4-py3-none-any.whl                    # sha256 to pin
unzip -l dl/*.whl | grep -i 'licen\|METADATA'
unzip -p dl/*.whl 'packaging-26.4.dist-info/METADATA' | grep -n '^Metadata-Version\|^License\|^Version'
```

- The registry shows the same metadata: `https://pypi.org/pypi/<name>/<version>/json`,
  field `info.license_expression` *(from memory)*, as well as `info.license` and
  `info.classifiers`.
- For an installed distribution: `python -m importlib.metadata`, or
  `importlib.metadata.metadata("<name>")["License-Expression"]` *(from memory)*.
- Unpack into an empty directory of its own and do not import or run anything from it.

## Mapping to targets

`http_archive` with the wheel (`type = "zip"`, no `strip_prefix`), or a
repository rule from the Python rules, and a `build_file` that points at
`<name>-<version>.dist-info/licenses/`.

### `Apache-2.0 OR BSD-2-Clause`: `packaging` 26.4

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_disjunction.bzl", "license_disjunction")

license_disjunction(
    name = "license",  # Apache-2.0 OR BSD-2-Clause
    licenses = [":license_apache_2_0", ":license_bsd_2_clause"],
    text = "packaging-26.4.dist-info/licenses/LICENSE",  # the "either of" notice
)

license(
    name = "license_apache_2_0",
    kind = "@package_metadata//licenses/spdx:Apache-2.0",
    text = "packaging-26.4.dist-info/licenses/LICENSE.APACHE",
)

license(
    name = "license_bsd_2_clause",
    kind = "@package_metadata//licenses/spdx:BSD-2-Clause",
    text = "packaging-26.4.dist-info/licenses/LICENSE.BSD",
)
```

The `LICENSE` file is neither license, so it goes in the `text` of the
`license_disjunction`, which covers what the licenses have no file of their own for.
`purl`: `pkg:pypi/packaging@26.4`.

### An old-style distribution, like `packaging` 25.0

Only classifiers, which map to the same two licenses, but without the `OR`
(two classifiers do not tell whether they are a choice or both apply). The
repository's `LICENSE` file says "either", so the classifiers alone would give the
wrong answer. Read the file.

## Examples by case

Found in the top 6000 PyPI projects by downloads (PyPI JSON, read 2026-12-14).
5999 answered. 2030 of them (34%) have a `License-Expression`, and 252 declare
nothing at all.

| Case | Example | In the sample |
| :--- | :------ | :------------ |
| Single SPDX id | `urllib3` 2.8.0 `MIT` | 1959 |
| `OR` | `cryptography` 51.0.1 `Apache-2.0 OR BSD-3-Clause` | 37 |
| `AND` | `aiohttp` 3.14.5 `Apache-2.0 AND MIT`; `numpy` 2.5.5 lists five | 33 |
| `WITH` exception | `wasmtime` 51.0.0 `Apache-2.0 WITH LLVM-exception`; `jdk4py` 25.0.5.1 `GPL-2.0-only WITH Classpath-exception-2.0` | 6 |
| Parentheses | `orjson` 3.13.0 `MPL-2.0 AND (Apache-2.0 OR MIT)`; `marisa-trie` 1.4.2 `MIT AND (BSD-2-Clause OR LGPL-2.1-or-later)` | 3 |
| `LicenseRef-` | `nvidia-cublas` 13.11.0.59 `LicenseRef-NVIDIA-Proprietary` | 27 |
| Legacy free text, with exception | `pyinstaller` 6.22.3 `GPLv2-or-later with a special exception…`; `psycopg2` 2.9.13 `LGPL with exceptions` | 9 mention an exception |
| Legacy, name only in a classifier | `requests` 2.34.2 (`license` `Apache-2.0`, classifier `Apache Software License`) | |

`WITH` and `AND` of `llvmlite` 0.50.0 (`BSD-2-Clause AND Apache-2.0 WITH
LLVM-exception`) show the two together. Mapping is the same as in
[rust.md](rust.md): a `license` with `exception = ...` per `WITH`, nested under a
`license_conjunction`.

`nvidia-cublas` uses a custom id, which needs a `license_kind` of your own:

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_kind.bzl", "license_kind")

license_kind(
    name = "nvidia_proprietary_kind",
    full_name = "NVIDIA proprietary license",
    identifier = "LicenseRef-NVIDIA-Proprietary",
)

license(
    name = "license",
    kind = ":nvidia_proprietary_kind",
    text = "nvidia_cublas-13.11.0.59.dist-info/licenses/LICENSE",  # check the file name in the wheel
)
```

*(From memory)* PEP 639 expects a `LicenseRef-` to be explained by a file listed
in `License-File`. Check that against the wheel's `licenses/` directory.

## Pitfalls

- Many distributions on PyPI still use the old fields, or only a free-text
  `License:` that holds a whole license text.
- `License-Expression` is the declaration of the build backend's input. Nothing
  checks it against the files.
- A wheel includes the files that `license-files` matched. An sdist and a wheel of
  the same release can differ, so pick one and say which.
- Bundled or vendored code (for example under `_vendor/`) has its own license, and
  is not covered by the top-level expression.
