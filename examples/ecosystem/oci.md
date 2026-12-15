# OCI container images

Status of the facts below: the OCI image-spec annotation text was read from its
repository. The config labels, manifest annotations and index annotations of 103
published images (Docker Hub and GHCR, tag `latest`, linux/amd64) were read
through the registry API on 2026-12-14. A second set of values comes from
Dockerfiles and `docker-bake.hcl` files found with GitHub code search, which shows
what authors write and not what was published. `docker`, `crane` and `skopeo`
were not run. Statements marked *(from memory)* were not checked.

## Where an image declares its license

The OCI image spec defines an annotation key for it:

> **org.opencontainers.image.licenses** License(s) under which contained software is distributed as an [SPDX License Expression][spdx-license-expression].

So it is a string, with SPDX expression syntax, on the image. Where it lives:

| Where | How |
| :---- | :-- |
| The image config, `config.Labels` | `LABEL org.opencontainers.image.licenses="MIT"` in a Dockerfile. |
| The manifest or the image index, `annotations` | Set when the image is built or pushed, for example by BuildKit or a tool. |

Key points *(from memory)*:

- The label is one string for the whole image. It usually states the license of
  the project's own code, and does not cover the base image or the packages
  installed in the layers. A `debian` base layer has its own `copyright` files,
  and an `alpine` base layer has the `L:` license of each installed package in its
  package database (see [debian.md](debian.md) and [alpine.md](alpine.md)).
- The label is optional, and many images lack it: 32 of the 103 published images
  read carry it, and only 3 of the 45 Docker official images (`mariadb`, `caddy`,
  `solr`). `python:3.12-slim` has annotations for the base image, source and
  revision, and none for the license.
- A build can also attach an SBOM as an attestation (BuildKit, `cosign`), which
  lists the packages and their licenses.

## Introspecting an image

```sh
# Not run here *(from memory)*:
crane config <image> | jq '.config.Labels["org.opencontainers.image.licenses"]'
skopeo inspect docker://<image> | jq '.Labels'
docker buildx imagetools inspect <image> --format '{{json .Manifest.Annotations}}'
```

Without a tool, the registry API (Docker Registry HTTP API v2) gives the same, and
this is what was run to read the 103 images:

1. Ask the registry for an anonymous pull token (the token endpoint is in the
   `WWW-Authenticate` header of a `401` from `/v2/`).
2. `GET /v2/<name>/manifests/<tag>` with `Accept` for the OCI and Docker index and
   manifest types. Keep the `annotations` of the index if there is one.
3. If it is an index, pick the `linux/amd64` entry and fetch its manifest. Keep
   its `annotations`.
4. `GET /v2/<name>/blobs/<config digest>` and read `config.Labels`.

The license can be in any of the three places (index annotations, manifest
annotations, config labels), see the examples.

For the contents, unpack the layers into an empty directory of their own, and read
the package databases (`/var/lib/dpkg/status` and `/usr/share/doc/*/copyright`
for Debian-based images, `/lib/apk/db/installed` for Alpine *(from memory)*).

## Mapping to targets

The label becomes a `license` graph for the image's own package. The packages
inside the layers are separate packages, each with its own `package_metadata`,
using the ecosystem pages.

`purl`: `pkg:oci/<name>@<digest>` *(from memory)*.

### A single identifier

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")

license(
    name = "license",
    kind = "@package_metadata//licenses/spdx:MIT",
)
```

### An expression: `MIT AND (MIT OR Unlicense)`

Found in `orka-agents/orka` (`workers/acp/images/opencode/Dockerfile`). The same
identifier appears twice, so it needs two targets:

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_conjunction.bzl", "license_conjunction")
load("@package_metadata//licenses/rules:license_disjunction.bzl", "license_disjunction")

license_conjunction(
    name = "license",  # MIT AND (MIT OR Unlicense)
    licenses = [":mit", ":mit_or_unlicense"],
)

license_disjunction(
    name = "mit_or_unlicense",
    licenses = [":mit_choice", ":unlicense"],
)

license(name = "mit", kind = "@package_metadata//licenses/spdx:MIT")
license(name = "mit_choice", kind = "@package_metadata//licenses/spdx:MIT")
license(name = "unlicense", kind = "@package_metadata//licenses/spdx:Unlicense")
```

### A custom reference: `LicenseRef-Proprietary`

```starlark
load("@package_metadata//licenses/rules:license_kind.bzl", "license_kind")

license_kind(
    name = "proprietary_kind",
    full_name = "Proprietary",
    identifier = "LicenseRef-Proprietary",
)
```

with a `license` on `:proprietary_kind` and the file that has the terms as `text`.

## Examples by case

### Published images

Read through the registry API from 103 images (45 Docker official images, 37 other
Docker Hub images, 21 GHCR images), tag `latest`, 2026-12-14. 17 more were
requested and not found. 32 images carry `org.opencontainers.image.licenses`.

| Case | Example | Where it is |
| :--- | :------ | :---------- |
| Single SPDX id | `jenkins/jenkins` `MIT`; `caddy` `Apache-2.0`; `hashicorp/terraform` `BUSL-1.1`; `vaultwarden/server` `AGPL-3.0-only` | config label |
| `AND` | `curlimages/curl` `curl AND MIT` | config label |
| Deprecated SPDX id | `mariadb` `GPL-2.0`; `adguard/adguardhome` `GPL-3.0`; `mealie` `AGPL-3.0` | config label |
| Not SPDX | `prom/prometheus` `Apache License 2.0` (also `prom/node-exporter` and `ghcr.io/prometheus/prometheus`) | config label |
| Placeholder | `open-webui/open-webui` `NOASSERTION` | config label |
| Only in the manifest annotations | `gitea/gitea` `MIT` | manifest annotation |
| In all three places | `nginxinc/nginx-unprivileged` and `cloudnative-pg` `Apache-2.0` | label, manifest and index |
| Label and index | `apache/airflow` and `astral-sh/uv` `Apache-2.0` | label, index |
| No license anywhere | `python:3.12-slim`, 42 of the 45 official images | |
| Other keys | `io.artifacthub.package.license` (2 images), `com.redhat.license_terms` (2) | config label |

`OR`, `WITH`, parentheses and `LicenseRef-` did not occur in these 103 images. They
did occur in Dockerfiles, below.

### Values in Dockerfiles

Values of the label found in Dockerfiles and `docker-bake.hcl` files on GitHub. The
"matches" are results of the code search, not counts of images, and a repository
can match several times. These are what authors wrote, which may differ from what
was published.

| Case | Example | Where |
| :--- | :------ | :---- |
| Single SPDX id | `MIT`, `Apache-2.0`, `AGPL-3.0-only`, `MPL-2.0` | the most frequent values |
| `OR` | `MIT OR Apache-2.0` | `typst-community/tytanic` |
| `OR` | `BSD-3-Clause OR Apache-2.0` | `isce-framework/sweets` |
| `AND` | `Apache-2.0 AND LGPL-3.0-only AND GPL-3.0-only` | `home-ops/librespeed-exporter` |
| `WITH` exception | `GPL-2.0-only WITH Classpath-exception-2.0` | `boxcutter/oci`, an OpenJDK image |
| Parentheses | `MIT AND (MIT OR Unlicense)` | `orka-agents/orka` |
| `LicenseRef-` | `LicenseRef-Proprietary` | `danezi/truck-loading-optimizer` |
| `LicenseRef-` in an expression | `Unlicense AND GPL-3.0-or-later AND LicenseRef-Cambrian-Open-License-Agreement` | `frapercan/PROTEA` |
| `LicenseRef-` with `WITH` (invalid) | `LicenseRef-VPL WITH AGPL-3.0-only` | `unattended-backpack/petros` |
| Not SPDX | `Apache License 2.0`, `GNU Affero General Public License v3.0`, `GPL v2.0`, `MIT+APACHE_2.0` | several |
| A URL | `https://github.com/john-lazarus/dropbox-consumer/blob/main/LICENSE` | `john-lazarus/dropbox-consumer` |
| A placeholder filled in at build time | `${LICENSE}`, `$IMAGE_LICENSE`, `{{LICENSE}}` | many, so the Dockerfile alone does not tell |

In `LicenseRef-VPL WITH AGPL-3.0-only` the part after `WITH` is a license, not an
exception, so it is not a valid expression. Treat such a value as free text and
decide by reading the project.

Variables (`${LICENSE}`) are the most common non-literal form: the value comes from
a build argument, often the license of the repository found by a tool, so read the
published image and not the Dockerfile *(from memory: for example the
`docker/metadata-action` fills the label from the repository)*.

## Pitfalls

- A label describes what the image author says about the image, not what is in
  the layers. Base images and installed packages have their own licenses.
- Look in all three places. `gitea/gitea` has the license only as a manifest
  annotation, and a tool that reads only config labels would miss it.
- Values drift from SPDX: `Apache License 2.0`, `GPL-3.0` (deprecated) and
  `NOASSERTION` all occur on popular images.
- Multi-platform images are an index of manifests. The label may be on the
  manifest, in the config of one platform, or on the index, and may differ.
- Values are free strings, so expect names that are not SPDX, URLs, empty values
  and invalid expressions.
