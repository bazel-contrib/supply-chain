# We expect that all license_kind rules used by an organization exist in a
# central place in their source repository.
#
# - This allows centralized audit and, with suport from the SCM, an assurance
#   that individual developers are not adding new license kinds to the code
#   base without authorization.
# - When third party packages are used, they might come with license rules
#   pointing to well known license_kinds from @supply_chain_tools/licenses.
#   At import time, users can mechanically transform those target paths from
#   @supply_chain_tools to their own license_kind repository.
# - The conditions for each license_kind may be customized for the organzation's
#   needs, and not match the conditions used by the canonical versions from
#   @supply_chain_tools.
# - In rare cases, a third_party project will define their own license_kinds.
#   There is no reasonable automatic handling of that. Organizations will have
#   to hand inspect the license text to see if it matches the conditions, and
#   then will have to hand import it to their private license_kind repository.

load("@package_metadata//licenses/rules:license_exception_kind.bzl", "license_exception_kind")
load("@package_metadata//licenses/rules:license_kind.bzl", "license_kind")

package(default_visibility = ["//visibility:public"])

# license_kind rules generally appear in a central location per workspace. They
# are intermingled with normal target build rules
license_kind(
    name = "generic_notice",
    full_name = "a sample generic license",
    identifier = "LicenseRef-generic-notice",
    # TODO: Bring back conditions on kind.
)

license_kind(
    name = "generic_restricted",
    full_name = "a sample generic license",
    identifier = "LicenseRef-generic-restricted",
)

license_kind(
    name = "unencumbered",
    full_name = "a sample unencumered license",
    identifier = "unencumbered",
)

license_kind(
    name = "lgpl_like",
    full_name = "a sample generic license",
    identifier = "LGPL",
)

license_kind(
    name = "acme_corp_paid",
    full_name = "The ACME per seat license.",
    identifier = "LicenseRef-acme",
)

# A custom (non-SPDX) license. Custom license identifiers must start with
# `LicenseRef-` to be usable in a license expression.
license_kind(
    name = "acme_commercial",
    full_name = "ACME Commercial License",
    identifier = "LicenseRef-acme-commercial",
)

# A custom license exception. Custom exception identifiers must start with
# `AdditionRef-` and declare it with `license_exception_kind` to be usable after
# `WITH`.
license_exception_kind(
    name = "acme_linking_exception",
    full_name = "ACME Linking Exception",
    identifier = "AdditionRef-acme-linking",
)
