load("@package_metadata//purl:purl.bzl", "purl")
load("@rules_go//go:def.bzl", "go_binary", "go_library", "go_test")

package(
    default_package_metadata = [
        "//:package_metadata",
    ],
)

go_library(
    name = "spdx_lib",
    srcs = [
        "license_2_3.go",
        "license_3_0_1.go",
        "main.go",
        "patch_2_3.go",
        "patch_3_0_1.go",
        "spdx_2_3.go",
        "spdx_3_0_1.go",
    ],
    importpath = "github.com/bazel-contrib/supply-chain/lib/supplychain-go/cmd/spdx",
    visibility = ["//visibility:private"],
    # A purl without a version does not identify the tool, and "HEAD" is not
    # a version: development builds do not report one.
    x_defs = {"toolPURL": "" if module_version() in (None, "HEAD") else purl.bazel(
        module_name(),
        module_version(),
    )},
    deps = [
        "//:supplychain-go",
        "//internal/sbom",
        "//internal/spdxnamespace",
        "@com_github_spdx_tools_golang//json",
        "@com_github_spdx_tools_golang//spdx",
        "@com_github_spdx_tools_golang//spdx/v2/common",
        "@com_github_spdx_tools_golang//spdx/v3/v3_0",
        "@com_github_spdx_tools_golang//tagvalue",
        "@com_github_spdx_tools_golang//yaml",
    ],
)

go_binary(
    name = "spdx",
    embed = [":spdx_lib"],
    visibility = ["//visibility:public"],
)

go_test(
    name = "spdx_test",
    srcs = [
        "main_test.go",
        "patch_test.go",
        "spdx_2_3_test.go",
        "spdx_3_0_1_test.go",
    ],
    embed = [":spdx_lib"],
    deps = [
        "//internal/sbom",
        "@com_github_spdx_tools_golang//spdx/v3/v3_0",
    ],
)
