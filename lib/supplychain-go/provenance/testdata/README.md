# Test data

Provenance and package metadata files for a small Go binary packaged into a
container image. Paths inside the files are relative to the module root
(`lib/supplychain-go`). `bazel test` runs from there (`rundir` in `BUILD`);
tests run by `go test` change into it first.

```
image (container)
└── contains ──────────── app (application)
                          ├── static_link ───── server (library)
                          │                     ├── static_link ───── config ⬇
                          │                     ├── static_link ───── uuid (library)       [uuid]
                          │                     └── test_dependency ─ testify (library)
                          ├── static_link ───── config (library)
                          │                     ├── static_link ───── yaml (library)       [yaml]
                          │                     └── depends_on ────── config_files (file)
                          ├── dynamic_link ──── zlib (library)                             [zlib]
                          └── dev_dependency ── compiler (application)
```

`[name]` marks nodes with `<name>.package-metadata.json` attached.

Notable properties:

- Every `DependencyType` and the component types `container`, `application`,
  `library` and `file` are used.
- `config` is reachable through both `app` and `server` (a diamond).
- `image` has an explicit `id`; all other nodes get a derived one.
- Post-order traversal from `image` visits: `yaml`, `config_files`, `config`,
  `uuid`, `testify`, `server`, `zlib`, `compiler`, `app`, `image`.
