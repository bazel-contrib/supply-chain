load("@rules_go//go:def.bzl", "go_library", "go_test")

package(
    default_package_metadata = [
        "//:package_metadata",
    ],
)

go_library(
    name = "jsonfile",
    srcs = ["jsonfile.go"],
    importpath = "github.com/bazel-contrib/supply-chain/lib/supplychain-go/internal/jsonfile",
    visibility = ["//:__subpackages__"],
)

go_test(
    name = "jsonfile_test",
    srcs = ["jsonfile_test.go"],
    embed = [":jsonfile"],
    deps = [
        "@com_github_stretchr_testify//assert",
        "@com_github_stretchr_testify//require",
    ],
)
