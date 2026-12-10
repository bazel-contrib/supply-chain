load("@rules_go//go:def.bzl", "go_library", "go_test")

package(
    default_package_metadata = [
        "//:package_metadata",
    ],
)

go_library(
    name = "sbom",
    srcs = [
        "classify.go",
        "genconfig.go",
        "status.go",
        "validate.go",
    ],
    importpath = "github.com/bazel-contrib/supply-chain/lib/supplychain-go/internal/sbom",
    visibility = ["//:__subpackages__"],
    deps = ["@rules_go//go/runfiles"],
)

go_test(
    name = "classify_test",
    srcs = ["classify_test.go"],
    deps = [
        ":sbom",
        "@com_github_stretchr_testify//assert",
        "@com_github_stretchr_testify//require",
    ],
)

go_test(
    name = "sbom_test",
    srcs = ["classify_test.go"],
    deps = [
        ":sbom",
        "@com_github_stretchr_testify//assert",
        "@com_github_stretchr_testify//require",
    ],
)
