# Helm charts

## Where a chart declares its license

`Chart.yaml` has **no license field**. A chart declares one in one of three
ways, all by convention:

| Where | Format |
| :---- | :----- |
| A `LICENSE` file in the chart directory | Free text. The Helm documentation lists it as an optional "plain text file containing the license for the chart". |
| The `artifacthub.io/license` annotation in `Chart.yaml` | Documented as an SPDX identifier, e.g. `Apache-2.0`. Charts also put expressions and `LicenseRef-` values in it, see "Examples by case". [Artifact Hub](https://artifacthub.io) reads the `LICENSE` file by default, and the annotation overrides it. |
| Vendor conventions | For example Bitnami: an `SPDX-License-Identifier:` comment at the top of `Chart.yaml` and an `annotations: licenses:` entry. These are not Helm features. |

```yaml
# Chart.yaml
annotations:
  "artifacthub.io/license": Apache-2.0
```

The license of a chart is the license of the chart itself: its templates and
values. The Helm documentation states that the application the chart installs
can have "separate license(s)", and the images and subcharts (`dependencies:`
in `Chart.yaml`) each have their own. Do not use a chart's license for them.

Many charts declare nothing in the chart directory. They rely on the `LICENSE`
of the repository root, which `helm package` does not include in the packaged
chart. For those, the license can only be found in the repository.

Examples of what is found in real charts (read from their repositories):

| Chart | Declaration |
| :---- | :---------- |
| `prometheus-community` `kube-state-metrics` 9.2.0 | `artifacthub.io/license: Apache-2.0`, no `LICENSE` file in the chart directory |
| `bitnami/redis` 23.1.3 | `licenses: Apache-2.0` annotation and an SPDX header comment, no `LICENSE` file in the chart directory |
| `kubernetes/ingress-nginx` 4.15.1 | nothing in `Chart.yaml`, no `LICENSE` file in the chart directory |
| `argoproj/argo-helm` `argo-cd` 10.20.12 | nothing in `Chart.yaml`, no `LICENSE` file in the chart directory |

## Introspecting a chart

```sh
helm pull <repo>/<chart> --version <version> --untar   # fetch and unpack
helm show chart <chart>                                # Chart.yaml, with the annotations
helm show readme <chart>                               # often states the license
ls <chart>/ | grep -i 'licen\|copying\|notice'         # license files of the chart
```

A packaged chart is a gzipped tarball (`.tgz`), so `tar -tzf <chart>.tgz` lists
what the chart really ships. Look there, not only in the repository.

As with any download, unpack into an empty directory of its own and do not run
anything from it.

## Mapping to targets

Most charts have a single identifier, so most charts are a single `license`. Use
the `LICENSE` file of the chart as `text` when the chart has one. Charts that put
an expression in the annotation map like any other expression.

### `artifacthub.io/license: Apache-2.0`, with a `LICENSE` file

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")

license(
    name = "license",
    kind = "@package_metadata//licenses/spdx:Apache-2.0",
    text = "LICENSE",
)
```

### `artifacthub.io/license: Apache-2.0`, without a `LICENSE` file in the chart

Leave `text` out. If the repository-root `LICENSE` is the intended text, it can
be fetched with the same `http_archive` and referenced from there, but it is
then not part of the chart and you must say so in a comment.

```starlark
license(
    name = "license",
    kind = "@package_metadata//licenses/spdx:Apache-2.0",
)
```

### A chart that deploys other software

Declare the chart and the application separately, each with its own
`package_metadata`, so the application keeps its own license and `purl`. Do not
fold the application license into the chart's `license_conjunction` unless the
chart really contains that code.

## Examples by case

Two sources, read on 2026-12-14: 2460 charts from the Artifact Hub search API (the
API stopped returning results there, ordered by stars), and `Chart.yaml` files
found with GitHub code search. 1684 of the 2460 (68%) have no license at all in
Artifact Hub.

| Case | Example | Source |
| :--- | :------ | :----- |
| Single SPDX id | `volsync` `AGPL-3.0-or-later`; `n8n` `Apache-2.0`; 438 charts are `Apache-2.0`, 176 `MIT` | Chart.yaml, Artifact Hub |
| `OR` | `k8s-object-syncer` `Unlicense OR MIT OR Apache-2.0` (2 charts) | Artifact Hub |
| `OR` with a custom id | `nervosys/HyperMachine` `AGPL-3.0-only OR LicenseRef-Commercial` | Chart.yaml |
| `AND` | `systempromptio/systemprompt-template` `MIT AND BUSL-1.1` | Chart.yaml |
| `LicenseRef-` | `ethora-core` `LicenseRef-Ethora-Core-1.0`; `brokerium` `LicenseRef-PolyForm-Shield-1.0.0`; `adnoctem/charts` `cachet` `LicenseRef-Cachet`; `vibgrate/cli` `LicenseRef-Proprietary` | Artifact Hub, Chart.yaml |
| `WITH` exception | **none found** | |
| Parentheses | **none found** | |
| Not an SPDX value | `MIT License` (4), `Apache License 2.0`, `GPL3`, `GPL` | Artifact Hub |
| No declaration | `ingress-nginx` 4.15.1, `argo-cd` 10.20.12, 1684 charts | Chart.yaml, Artifact Hub |

The GitHub search is fuzzy about punctuation, so the absence of `WITH` and of
parentheses is not proof that no chart uses them.

`MIT AND BUSL-1.1` is a conjunction. `BUSL-1.1` is in the SPDX list, so no
custom kind is needed:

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

`AGPL-3.0-only OR LicenseRef-Commercial` needs a `license_kind` of your own for
the commercial license, as in [rust.md](rust.md).

## Pitfalls

- The annotation is the only machine-readable declaration, and it is optional.
  Absence of a declaration is not evidence of a license.
- Artifact Hub documents `artifacthub.io/license` as an SPDX identifier, but its
  own index has charts with an expression (`Unlicense OR MIT OR Apache-2.0`) and
  with `LicenseRef-` values. It also rewrites some values (for example
  `deprecated_GPL-3.0+`). Read the `Chart.yaml` for the exact string.
- The annotation and the `LICENSE` file can disagree. Check the file against the
  SPDX text of the identifier, with the tools listed in [rust.md](rust.md).
- Bitnami-style `licenses:` annotations are vendor-specific and may list the
  application, not the chart.
