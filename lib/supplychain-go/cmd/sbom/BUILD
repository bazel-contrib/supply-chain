load("@rules_go//go:def.bzl", "go_binary", "go_library")

package(
    default_package_metadata = [
        "//:package_metadata",
    ],
)

go_binary(
    name = "sbom",
    embed = [":sbom_lib"],
    visibility = ["//visibility:public"],
)

go_library(
    name = "sbom_lib",
    srcs = ["main.go"],
    importpath = "github.com/bazel-contrib/supply-chain/lib/supplychain-go/cmd/sbom",
    visibility = ["//visibility:private"],
    deps = ["//internal/sbom"],
)
