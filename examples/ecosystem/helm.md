# Helm charts

## Where the license is declared

`Chart.yaml` has no license field. A chart declares one in one of three ways, all by
convention:

| Where | Content |
| :---- | :------ |
| A `LICENSE` file in the chart directory | Free text. The Helm documentation lists it as an optional plain text file with the license for the chart. |
| The `artifacthub.io/license` annotation in `Chart.yaml` | Documented by [Artifact Hub](https://artifacthub.io) as an SPDX identifier. Charts also put expressions and `LicenseRef-` values in it. Artifact Hub reads the `LICENSE` file by default and the annotation overrides it. |
| Vendor conventions | Bitnami charts have an `SPDX-License-Identifier:` comment at the top of `Chart.yaml` and an `annotations: licenses:` entry. |

```yaml
# Chart.yaml
annotations:
  "artifacthub.io/license": Apache-2.0
```

The license of a chart covers the chart itself: its templates and values. The Helm
documentation says the application a chart installs can have separate licenses, and
subcharts (`dependencies:`) and images each have their own.

A chart can rely on the `LICENSE` in the repository root, which `helm package` does not
include in the packaged chart. The `kube-state-metrics` 9.2.0 chart has no license file.

`kube-state-metrics` 9.2.0 has `artifacthub.io/license: Apache-2.0` and no `LICENSE`
file in its chart directory. `bitnami/redis` 23.1.3 has `licenses: Apache-2.0` and the
SPDX comment. `ingress-nginx` 4.15.1 and `argo-cd` 10.20.12 declare nothing.

## Inspecting a chart

```sh
helm repo add pc https://prometheus-community.github.io/helm-charts
helm pull pc/kube-state-metrics --version 9.2.0 --untar
helm show chart pc/kube-state-metrics --version 9.2.0 | grep -n 'artifacthub.io/license'
ls kube-state-metrics | grep -i 'licen\|copying\|notice'
```

A packaged chart is a gzipped tarball, so `tar -tzf <chart>.tgz` lists what it really
ships. Unpack it into an empty directory and do not run anything from it.

## Mapping to targets

Nearly every chart in the sample has a single identifier, so it is a single `license`,
with the chart's `LICENSE` as `text` when it has one. An expression in the annotation maps like any
other.

### One identifier, with a `LICENSE` file

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")

license(
    name = "license",
    kind = "@package_metadata//licenses/spdx:Apache-2.0",
    text = "LICENSE",
)
```

### One identifier, no `LICENSE` in the chart

Leave `text` out. If the repository-root `LICENSE` is the intended text, say so in a
comment, because it is not part of the chart.

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")

license(
    name = "license",
    kind = "@package_metadata//licenses/spdx:Apache-2.0",
)
```

### `MIT AND BUSL-1.1`: `systempromptio/systemprompt-template`

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_conjunction.bzl", "license_conjunction")

license_conjunction(
    name = "license",  # MIT AND BUSL-1.1
    licenses = [":mit", ":busl"],
)

license(name = "mit", kind = "@package_metadata//licenses/spdx:MIT")
license(name = "busl", kind = "@package_metadata//licenses/spdx:BUSL-1.1")
```

### `AGPL-3.0-only OR LicenseRef-Commercial`: `nervosys/HyperMachine`

A `license_disjunction` of an AGPL `license` and a `license` on a `license_kind` of your
own, as in [rust.md](rust.md).

### A chart that deploys other software

Declare the chart and the application with separate `package_metadata` targets, so the
application keeps its own license and `purl`. Put the application license in the chart's
graph only if the chart contains that code.

## Examples

2460 charts from the Artifact Hub search API (ordered by stars), plus `Chart.yaml` files
found with GitHub code search. 1684 of the 2460 have no license in Artifact Hub.

| Case | Example |
| :--- | :------ |
| Single identifier | `volsync` `AGPL-3.0-or-later`; `n8n` `Apache-2.0` (438 charts are `Apache-2.0` and 176 `MIT`) |
| `OR` | `k8s-object-syncer` `Unlicense OR MIT OR Apache-2.0` (2 charts) |
| `OR` with a custom id | `nervosys/HyperMachine` `AGPL-3.0-only OR LicenseRef-Commercial` |
| `AND` | `systempromptio/systemprompt-template` `MIT AND BUSL-1.1` |
| `LicenseRef-` | `ethora-core` `LicenseRef-Ethora-Core-1.0`; `brokerium` `LicenseRef-PolyForm-Shield-1.0.0`; `adnoctem/charts` `cachet` `LicenseRef-Cachet`; `vibgrate/cli` `LicenseRef-Proprietary` |
| `WITH`, parentheses | - |
| Not SPDX | `MIT License` (4 charts), `Apache License 2.0`, `GPL3`, `GPL` |
| No declaration | `ingress-nginx` 4.15.1, `argo-cd` 10.20.12 |

Artifact Hub rewrites some values (for example `deprecated_GPL-3.0+`), so read the
`Chart.yaml` for the exact string. GitHub code search is fuzzy about punctuation, so
the missing `WITH` and parenthesized values are not proof that no chart uses them.

## Caveats

- The annotation is the only machine-readable declaration and it is optional. A chart
  without one can still declare a license in a `LICENSE` file or in a vendor
  annotation.
- The annotation and the `LICENSE` file can disagree. Check the file against the SPDX
  text of the identifier.
