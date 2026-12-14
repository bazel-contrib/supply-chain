"""Public API of `@package_metadata//licenses`."""

load("//licenses/providers:license_exception_info.bzl", _LicenseExceptionInfo = "LicenseExceptionInfo")
load("//licenses/providers:license_expression_info.bzl", _LicenseExpressionInfo = "LicenseExpressionInfo")
load("//licenses/providers:license_kind_info.bzl", _LicenseKindInfo = "LicenseKindInfo")
load("//licenses/rules:license.bzl", _license = "license")
load("//licenses/rules:license_conjunction.bzl", _license_conjunction = "license_conjunction")
load("//licenses/rules:license_disjunction.bzl", _license_disjunction = "license_disjunction")
load("//licenses/rules:license_exception.bzl", _license_exception = "license_exception")
load("//licenses/rules:license_exception_kind.bzl", _license_exception_kind = "license_exception_kind")
load("//licenses/rules:license_kind.bzl", _license_kind = "license_kind")

visibility("public")

# Providers.
LicenseExpressionInfo = _LicenseExpressionInfo
LicenseKindInfo = _LicenseKindInfo
LicenseExceptionInfo = _LicenseExceptionInfo

# Rules
license = _license
license_conjunction = _license_conjunction
license_disjunction = _license_disjunction
license_exception = _license_exception
license_exception_kind = _license_exception_kind
license_kind = _license_kind
