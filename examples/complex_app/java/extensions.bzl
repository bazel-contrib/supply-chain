"""Eclipse Temurin JDK repositories for the Java part of the app."""

load("@rules_java//toolchains:remote_java_repository.bzl", "remote_java_repository")

_RELEASE = "25.0.5.1+2"
_URL = "https://github.com/adoptium/temurin25-binaries/releases/download/jdk-{release}/OpenJDK25U-jdk_{arch}_{os}_hotspot_{version}_{build}.tar.gz"

def _url(*, arch, os):
    return _URL.format(
        release = _RELEASE.replace("+", "%2B"),
        arch = arch,
        os = os,
        version = _RELEASE.split("+")[0],
        build = _RELEASE.split("+")[1],
    )

def _temurin_impl(module_ctx):
    # `prefix = "temurin"` makes `--java_runtime_version=temurin_25` select these.
    remote_java_repository(
        name = "temurin25_linux",
        prefix = "temurin",
        version = "25",
        target_compatible_with = ["@platforms//os:linux", "@platforms//cpu:x86_64"],
        sha256 = "760f91b22c3efc9bd1b64ff950598231be82928cc807e30691a0e7a2995a62c0",
        strip_prefix = "jdk-" + _RELEASE,
        urls = [_url(arch = "x64", os = "linux")],
    )

    # The build host of the example. Its archive is an application bundle.
    remote_java_repository(
        name = "temurin25_macos_aarch64",
        prefix = "temurin",
        version = "25",
        target_compatible_with = ["@platforms//os:macos", "@platforms//cpu:aarch64"],
        sha256 = "248353ea41be39d5d2c1c67c7ce0ae4d1668966aacd0c5308464bc1be42f677b",
        strip_prefix = "jdk-{}/Contents/Home".format(_RELEASE),
        urls = [_url(arch = "aarch64", os = "mac")],
    )
    return module_ctx.extension_metadata(reproducible = True)

temurin = module_extension(
    implementation = _temurin_impl,
    doc = """Imports Eclipse Temurin 25 for linux/x86_64 and macos/aarch64.

The runtime toolchains are selected by `--java_runtime_version=temurin_25`.""",
)
