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
| [Alpine packages (apk)](alpine.md) | SPDX expressions (`L:` in `APKINDEX`), a few non-SPDX values | yes (`AND`, `OR`, `WITH`) | no, none of 7 packages checked ships a license text |
| [Helm](helm.md) | SPDX (annotation), optional | single | no |

"By convention" means the file names (`LICENSE-MIT`, `LICENSE.APACHE`) suggest
the pairing but nothing declares it, so confirm it against the SPDX text.

Every page opens with what was checked against a real package, and marks the
statements that were not as *(from memory)*. The Alpine row rests on the v3.25
`main` index and seven packages. The Maven "not really" is from memory.
