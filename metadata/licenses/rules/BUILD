exports_files(
    [
        "license.bzl",
        "license_conjunction.bzl",
        "license_disjunction.bzl",
        "license_exception.bzl",
        "license_exception_kind.bzl",
        "license_kind.bzl",
    ],
    visibility = ["//visibility:public"],
)

filegroup(
    name = "srcs",
    srcs = [
        "license.bzl",
        "license_conjunction.bzl",
        "license_disjunction.bzl",
        "license_exception.bzl",
        "license_exception_kind.bzl",
        "license_kind.bzl",
    ] + [
        "//licenses/private:srcs",
        "//licenses/providers:srcs",
        "//licenses/spdx:licenses.bzl",
        "//providers:srcs",
    ],
    visibility = ["//visibility:public"],
)
