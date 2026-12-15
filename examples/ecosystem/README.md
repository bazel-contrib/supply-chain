# Ecosystems

One page per package ecosystem, explaining where its packages declare license
information and how to expose it with `license`, `license_kind`,
`license_conjunction` and `license_disjunction`.

Each page follows the same outline:

1. Where the ecosystem declares licenses (manifest fields, license files).
2. How to introspect a package to read them.
3. How to map them to targets, using real packages as examples.
4. Pitfalls.

| Ecosystem | Page |
| :-------- | :--- |
| Rust (Cargo) | [rust.md](rust.md) |
