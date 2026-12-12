"""Builds a Java binary with a given JDK, whatever the command line says."""

# The `--java_runtime_version` of the runtime toolchains declared in
# //java:BUILD.bazel: the one of jdk_catalog's Azul Zulu, and the one of the
# Eclipse Temurin that //java:extensions.bzl imports.
_RUNTIME_VERSIONS = {
    "temurin": "temurin_25",
    "zulu": "remotejdk_25",
}

_JAVA_LANGUAGE_VERSION = "25"

def _with_jdk_transition_impl(_settings, attr):
    runtime_version = _RUNTIME_VERSIONS[attr.jdk]
    return {
        "//command_line_option:java_language_version": _JAVA_LANGUAGE_VERSION,
        "//command_line_option:java_runtime_version": runtime_version,
        "//command_line_option:tool_java_language_version": _JAVA_LANGUAGE_VERSION,
        "//command_line_option:tool_java_runtime_version": runtime_version,
    }

_with_jdk_transition = transition(
    implementation = _with_jdk_transition_impl,
    inputs = [],
    outputs = [
        "//command_line_option:java_language_version",
        "//command_line_option:java_runtime_version",
        "//command_line_option:tool_java_language_version",
        "//command_line_option:tool_java_runtime_version",
    ],
)

def _with_jdk_impl(ctx):
    binary = ctx.attr.binary[0]
    executable = binary[DefaultInfo].files_to_run.executable
    link = ctx.actions.declare_file(ctx.label.name)
    ctx.actions.symlink(
        output = link,
        target_file = executable,
        is_executable = True,
    )
    return [DefaultInfo(
        executable = link,
        files = depset([link]),
        runfiles = ctx.runfiles(files = [link]).merge(binary[DefaultInfo].default_runfiles),
    )]

with_jdk = rule(
    implementation = _with_jdk_impl,
    doc = """The `binary` built with the JDK `jdk`, for any value of `--java_runtime_version`.

The JDK is part of the build graph rather than of the command line: two targets
that use different JDKs can be built together.""",
    attrs = {
        "binary": attr.label(
            doc = "A `java_binary`.",
            cfg = _with_jdk_transition,
            executable = True,
            mandatory = True,
        ),
        "jdk": attr.string(
            doc = "`zulu` or `temurin`.",
            mandatory = True,
            values = _RUNTIME_VERSIONS.keys(),
        ),
    },
    executable = True,
)
