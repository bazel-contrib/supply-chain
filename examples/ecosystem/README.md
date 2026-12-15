# Ecosystems

One page per package ecosystem, explaining where its packages declare license
information and how to expose it with `license`, `license_kind`,
`license_conjunction` and `license_disjunction`.

Each page follows the same outline:

1. Where the ecosystem declares licenses (manifest fields, license files).
2. How to introspect a package to read them.
3. How to map them to targets, using real packages as examples.
4. Pitfalls.

## Comparison

| Ecosystem | Identifier | Expression | License file per identifier |
| :-------- | :--------- | :--------- | :-------------------------- |
| [Rust (Cargo)](rust.md) | SPDX (`license`), or a file (`license-file`) | yes | no, by convention |
| [Python (PEP 639)](python.md) | SPDX (`License-Expression`), older packages: classifiers | yes | no, `License-File` lists files only |
| [npm (JavaScript)](npm.md) | SPDX, or `SEE LICENSE IN <file>` | yes | no, by convention |
| [Java (Maven POM)](maven.md) | free text (`<name>`, `<url>`) | not really | no |
| [Debian packages](debian.md) | SPDX-like names (DEP-5) | yes (`or`, `and`) | yes (`Files:` plus `License:` paragraphs) |
| [Alpine packages (apk)](alpine.md) | SPDX expressions (`L:` in `APKINDEX`), a few `LicenseRef-` and non-SPDX values | yes (`AND`, `OR`, `WITH`) | no, none of 7 packages checked ships a license text |
| [Helm](helm.md) | SPDX in an annotation (optional), expressions and `LicenseRef-` also seen | mostly single, `OR` and `AND` seen | no |
| [Go modules](go.md) | none declared: license files, matched by tools | no, at most an SPDX tag inside a file | files are the only source, names vary (`LICENSE`, `COPYING`, `LICENCE`) |
| [OCI images](oci.md) | an SPDX expression in a label, optional | yes, free string | no, one string for the whole image |
| [C and C++ (Conan)](conan.md) | `license` attribute of the recipe: SPDX string, tuple or list | yes in strings, tuples and lists do not say `AND` or `OR` | recipes copy files to `licenses/`, no mapping |

## Real examples of each case

Each page has an "Examples by case" section with the packages found, the
versions, and the `license` graph for the interesting ones. The scans were run
on 2026-12-14. A dash means none was found in the sample.

| Case | [Rust](rust.md) | [Python](python.md) | [npm](npm.md) | [Maven](maven.md) | [Debian](debian.md) | [Alpine](alpine.md) | [Helm](helm.md) | [Go](go.md) | [OCI](oci.md) | [Conan](conan.md) |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| Single SPDX id | `tokio` | `urllib3` | `lodash` | n/a | `openssl` | `zlib` | `volsync` | `godotenv` (MIT, from `LICENCE`) | `jenkins/jenkins` `MIT` | `7bitconf` |
| `OR` | `syn` | `cryptography` | `type-fest` | `h2` (two `<license>`) | `libnet-dpap-client-perl` | `argon2` | `k8s-object-syncer` | - | `tytanic` | `fast_float` |
| `AND` | `ring` 0.17 | `aiohttp` | `pako` | `jetty-project` (two `<license>`) | `libplacebo` | `acl` | `systemprompt-template` | `filepath-securejoin` (tag in `COPYING.md`) | `librespeed-exporter` | `kleidiai` |
| `WITH` | `rustix` | `wasmtime` | `@bytecodealliance/jco` | `javax.servlet-api` (free text) | `drumgizmo` | `asterisk` | - | - | `boxcutter/oci` | `dqlite` |
| Parentheses | `unicode-ident` | `orjson` | - | n/a | `rustc-web` | `ada` | - | - | `orka` | `jhtrace-uni-algo` |
| `LicenseRef-` | `redisgears_core` (git) | `nvidia-cublas` | `@livekit/local-inference` | n/a | `knewstuff` | `docbook-xsl` | `cachet` | - | `truck-loading-optimizer` | `gli` |
| File or pointer only | `ring` 0.16 | `pyinstaller` (legacy) | `tinymce` | `ojdbc8` | `bzip2` | `agetty` | - | every module (no declaration) | a URL (`dropbox-consumer`) | `zulu-openjdk` (URL) |

"By convention" means the file names (`LICENSE-MIT`, `LICENSE.APACHE`) suggest
the pairing but nothing declares it, so confirm it against the SPDX text.

Every page opens with what was checked against a real package, and marks the
statements that were not as *(from memory)*.
