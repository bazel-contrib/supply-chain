# Python (PyPI)

## Where the license is declared

[PEP 639](https://peps.python.org/pep-0639/) adds two things to the core metadata
(version 2.4), written by build backends from `pyproject.toml`:

| `pyproject.toml` | `METADATA` | Content |
| :--------------- | :--------- | :------ |
| `license = "<SPDX expression>"` | `License-Expression:` | An SPDX license expression. Custom `LicenseRef-<idstring>` identifiers are allowed. |
| `license-files = ["LICEN[CS]E*", ...]` | `License-File:` (one per file) | Globs of the files holding license texts. |

In a wheel the files are under `<name>-<version>.dist-info/licenses/`.

Older packages use the free-text `License:` field and `Classifier: License :: OSI
Approved :: ...`. Neither is an SPDX expression, and several classifiers do not say
whether the licenses are alternatives or cumulative.

`packaging` shows both. Version 25.0 has two license classifiers (Apache and BSD) and
three `License-File` lines. Version 26.4 has:

```
License-Expression: Apache-2.0 OR BSD-2-Clause
License-File: LICENSE
License-File: LICENSE.APACHE
License-File: LICENSE.BSD
```

`License-File` does not say which file belongs to which identifier. The names help,
but the root `LICENSE` of `packaging` is what states it: it says the software is
available under either license, found in `LICENSE.APACHE` or `LICENSE.BSD`.

## Inspecting a distribution

A wheel is a zip file and an sdist is a gzipped tar:

```sh
pip download packaging==26.4 --no-deps --only-binary :all: -d dl/
shasum -a 256 dl/packaging-26.4-py3-none-any.whl     # the sha256 to pin
unzip -l dl/*.whl | grep -i 'licen\|METADATA'
unzip -p dl/*.whl 'packaging-26.4.dist-info/METADATA' | grep '^Metadata-Version\|^License'
```

`https://pypi.org/pypi/<name>/<version>/json` reports the same under
`info.license_expression`, `info.license` and `info.classifiers`. For an installed
distribution:

```python
import importlib.metadata as m
m.metadata("packaging")["License-Expression"]      # 'Apache-2.0 OR BSD-2-Clause'
m.metadata("packaging").get_all("License-File")    # ['LICENSE', 'LICENSE.APACHE', 'LICENSE.BSD']
```

Unpack downloads into an empty directory and do not import anything from
them.

## Mapping to targets

Use `http_archive` with the wheel (`type = "zip"`) and a `build_file`, a BUILD file of
your own that declares the targets below. It is placed at the root of the extracted
wheel, so the `text` paths are relative to that root. `purl`: `pkg:pypi/packaging@26.4`.

### `Apache-2.0 OR BSD-2-Clause`: `packaging` 26.4

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_disjunction.bzl", "license_disjunction")

license_disjunction(
    name = "license",  # Apache-2.0 OR BSD-2-Clause
    licenses = [":license_apache_2_0", ":license_bsd_2_clause"],
    text = "packaging-26.4.dist-info/licenses/LICENSE",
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

`LICENSE` is neither license, so it goes on the `license_disjunction`, whose `text` is
the fallback for identifiers that have no file of their own. Both licenses have one
here.

### A custom identifier: `repoze-lru` 0.8

`License-Expression: LicenseRef-Repoze-BSD-derived`, with `LICENSE.txt` in
`dist-info/licenses/`:

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_kind.bzl", "license_kind")

license_kind(
    name = "repoze_bsd_derived_kind",
    full_name = "Repoze BSD-derived license",
    identifier = "LicenseRef-Repoze-BSD-derived",
)

license(
    name = "license",
    kind = ":repoze_bsd_derived_kind",
    text = "repoze_lru-0.8.dist-info/licenses/LICENSE.txt",
)
```

### `WITH` and parentheses

`llvmlite` 0.50.0 declares `BSD-2-Clause AND Apache-2.0 WITH LLVM-exception`, and
`orjson` 3.13.0 declares `MPL-2.0 AND (Apache-2.0 OR MIT)`. They map as in
[rust.md](rust.md): a `license` with `exception = ...` for each `WITH`, and nested
conjunctions and disjunctions for the parentheses.

## Examples

From the 6000 most downloaded projects. 34% of them (2030) have a
`License-Expression`, and 252 declare nothing.

| Case | Example | Projects |
| :--- | :------ | -------: |
| Single identifier | `urllib3` 2.8.0 `MIT` | 1959 |
| `OR` | `cryptography` 51.0.1 `Apache-2.0 OR BSD-3-Clause` | 37 |
| `AND` | `aiohttp` 3.14.5 `Apache-2.0 AND MIT`; `numpy` 2.5.5 has five | 33 |
| `WITH` | `wasmtime` 51.0.0 `Apache-2.0 WITH LLVM-exception`; `jdk4py` 25.0.5.1 `GPL-2.0-only WITH Classpath-exception-2.0` | 6 |
| Parentheses | `orjson` 3.13.0; `marisa-trie` 1.4.2 `MIT AND (BSD-2-Clause OR LGPL-2.1-or-later)` | 3 |
| `LicenseRef-` | `repoze-lru` 0.8; `nvidia-cublas` 13.11.0.59 `LicenseRef-NVIDIA-Proprietary` | 27 |
| Free text with an exception | `pyinstaller` 6.22.3 `GPLv2-or-later with a special exception…`; `psycopg2` 2.9.13 `LGPL with exceptions` | 9 |
| Classifier only | `requests` 2.34.2: `license` `Apache-2.0` and the classifier `Apache Software License` | |

## Caveats

- 66% of the sampled projects have no `License-Expression`. They use the old fields,
  free text in `License:`, or nothing.
- Nothing checks `License-Expression` against the files.
- A wheel contains the files that `license-files` matched. An sdist and a wheel of the
  same release can differ, so say which one you read.
