load("@rules_go//go:def.bzl", "go_library", "go_test")

package(
    default_package_metadata = [
        "//:package_metadata",
    ],
)

go_library(
    name = "provenance",
    srcs = [
        "component_type.go",
        "dependency_info.go",
        "dependency_type.go",
        "doc.go",
        "provenance_info.go",
        "traverse.go",
    ],
    importpath = "github.com/bazel-contrib/supply-chain/lib/supplychain-go/provenance",
    visibility = ["//visibility:public"],
    deps = [
        "//:supplychain-go",
        "//internal/jsonfile",
        "//label",
        "@com_github_google_uuid//:uuid",
    ],
)

go_test(
    name = "provenance_test",
    srcs = [
        "dependency_info_test.go",
        "provenance_info_test.go",
        "traverse_integration_test.go",
        "traverse_test.go",
    ],
    data = glob(["testdata/**"]),
    embed = [":provenance"],
    # Paths inside testdata are relative to the module root.
    rundir = ".",
    deps = [
        "//:supplychain-go",
        "//label",
        "@com_github_google_uuid//:uuid",
        "@com_github_stretchr_testify//assert",
        "@com_github_stretchr_testify//require",
    ],
)
