# Complex app

This standalone Bazel module builds a multi-language web application and OCI
images for both glibc and musl Linux. Its `MODULE.bazel` locally overrides
`package_metadata`, `supply-chain-go`, and `supply_chain_tools` with the
corresponding directories in this checkout.

The Go/cgo server embeds the generated frontend and serves an OpenAPI
document generated from `openapi.json`. It also exposes Python and Java
helpers. A separate Node.js service and the Python, Java, and Go programs are
packaged as image layers. The Ubuntu-based OCI manifests include Node.js and
Java in the glibc variant; the musl variant includes the Python helper and
statically linked Go server.

## Java runtimes

The Java part is built and run with the Azul Zulu JDK 25 that
[jdk_catalog](https://github.com/bazel-contrib/jdk_catalog) pins and registers.
`//java:runtime_java_temurin` is the same program built with Eclipse Temurin 25
instead, which this module imports itself (`//java:extensions.bzl`) since jdk_catalog does not pin Temurin
for x86_64 and arm64.

```sh
bazel build //java:runtime_java //java:runtime_java_temurin
```

The JDK is chosen in the build graph, not on the command line: `with_jdk`
(`//java:with_jdk.bzl`) is a rule that builds a `java_binary` under a
transition setting the JDK options, so both programs build in one invocation
and `.bazelrc` has nothing to say about Java.

Neither JDK is an upstream project: each is a vendor's build of OpenJDK. In the
reports, the JDK is a package with the vendor as its `supplier` and
`originator`, and the OpenJDK it is derived from as its `ancestor`
(`//java:BUILD.bazel`). The ancestor is a `package_metadata` of its own, shared by
both JDKs, with its CPE and originator. The values are those of the `release` file at the root
of the JDK:

| `release` | Zulu | Temurin | Reported as |
|---|---|---|---|
| `IMPLEMENTOR` | `Azul Systems, Inc.` | `Eclipse Adoptium` | `supplier` and `originator` |
| `IMPLEMENTOR_VERSION` | `Zulu25.38+201-CA` | `Temurin-25.0.5.1+2` | version of the package |
| `JAVA_VERSION` | `25.0.5.1` | `25.0.5.1` | version of the `ancestor` |

They are written by hand. A JDK is a toolchain, which the SBOM does not follow,
so `//java:jdk_release` copies the `release` file of the resolved JDK into the
runfiles of the Java program. That attaches the metadata to the program and to
the image, and fails the build if the `release` file says something else than
the metadata does, e.g. after a JDK pin is refreshed.

```sh
bazel build //java:runtime_java_cyclonedx //java:runtime_java_spdx
bazel build //java:runtime_java_temurin_cyclonedx
```

## libc variants

The `//:libc` build setting selects `glibc` (the default) or `musl`.
`//libc_variants:container_glibc` and
`//libc_variants:container_musl` transition the same manifest to each setting;
`//:container_index` combines both manifests. Both describe `linux/amd64`.
Since OCI platform descriptors do not identify libc, a container runtime
cannot choose between them based on libc automatically.

```sh
# Build the default glibc container and its reports.
bazel build //:container //:container_cyclonedx //:container_spdx

# Select musl.
bazel build //:container --//:libc=musl

# Build both variants and the index reports.
bazel build //:container_index
bazel build //:container_index_cyclonedx //:container_index_spdx

# Run the integration tests natively on the host.
bazel test --config=itest //:itest
```

SBOM targets are generated from the selected image or image index using the
repository's SBOM rules. CycloneDX and SPDX targets are available for both
the single container and the index.
