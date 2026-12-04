load("@rules_go//go:def.bzl", "go_library")

package(
    default_package_metadata = [
        "//:package_metadata",
    ],
)

go_library(
    name = "spdxnamespace",
    srcs = ["namespace.go"],
    importpath = "github.com/bazel-contrib/supply-chain/lib/supplychain-go/internal/spdxnamespace",
    visibility = ["//:__subpackages__"],
)
