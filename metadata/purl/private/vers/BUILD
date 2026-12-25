load("//purl/private/vers:test.bzl", "vers_test")

exports_files(
    [
        "cases.bzl",
        "schemes.bzl",
        "test.bzl",
        "vers.bzl",
    ],
    visibility = [
        "//purl/private:__pkg__",
    ],
)

filegroup(
    name = "srcs",
    srcs = [
        "cases.bzl",
        "schemes.bzl",
        "test.bzl",
        "vers.bzl",
    ],
    visibility = [
        "//purl/private:__pkg__",
    ],
)

vers_test(
    name = "vers_test",
)
