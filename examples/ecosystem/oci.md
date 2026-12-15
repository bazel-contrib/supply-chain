# OCI container images

## Where the license is declared

The OCI image spec defines an annotation key for it:

> **org.opencontainers.image.licenses** License(s) under which contained software is distributed as an SPDX License Expression.

It is a string and it can be in three places:

| Where | How it gets there |
| :---- | :---------------- |
| The config's `Labels` | `LABEL org.opencontainers.image.licenses="MIT"` in a Dockerfile. |
| The manifest's `annotations` | Set when the image is built or pushed. |
| The image index's `annotations` | The same, on the index of a multi-platform image. |

`docker/metadata-action` writes the label from the license that GitHub detects for the
repository (`spdx_id`), which is why some images carry `NOASSERTION`.

The label is one string for the whole image. It says what the author declares about the
image, not what is in the layers: a Debian-based image contains
`/usr/share/doc/<package>/copyright` files and a `/var/lib/dpkg/status` file, and an
Alpine image has `lib/apk/db/installed`, which has a `P:` (package) and an `L:` (license)
line for every installed package (see [debian.md](debian.md) and [alpine.md](alpine.md)).
BuildKit can also attach an SBOM to an image as an attestation; its SBOMs follow the
SPDX standard, as an in-toto SPDX predicate.

The label is optional. Of 103 published images, 32 carry it, and only 3 of the 45 Docker
official images (`mariadb`, `caddy`, `solr`). `python:3.12-slim` has annotations for the
base image, source and revision and none for the license.

## Inspecting an image

```sh
crane config <image> | jq -r '.config.Labels["org.opencontainers.image.licenses"]'
docker buildx imagetools inspect <image> --format '{{json .Manifest.Annotations}}'
```

`crane config` returns `curl AND MIT` for `curlimages/curl`. `imagetools inspect` shows
the manifest annotations; check the index and the config as well.

The registry API gives the same without a tool:

1. `GET /v2/<name>/manifests/<tag>` without a token. The `401` has a
   `WWW-Authenticate` header with the token endpoint and the `scope` of the
   repository (`repository:<name>:pull`). The `401` of `/v2/` has no scope, and its
   token does not allow pulling.
2. Get an anonymous pull token from that endpoint, with the `scope`, and repeat the
   request with `Accept` for the OCI and Docker index and manifest media types. Keep
   the index's `annotations`.
3. For an index, pick the `linux/amd64` entry and fetch its manifest. Keep its
   `annotations`.
4. `GET /v2/<name>/blobs/<config digest>` and read `config.Labels`.

To look at the contents, `crane export <image> - | tar -tf - | grep copyright` or
`crane export <image> - | tar -xOf - lib/apk/db/installed`.

## Mapping to targets

The label becomes a `license` graph for the image's own package. The packages in the
layers are separate packages, each with its own `package_metadata`, described in the
ecosystem pages. `purl`: `pkg:oci/<name>@sha256%3A<digest>?repository_url=<registry>/<repository>`.

### One identifier

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")

license(
    name = "license",
    kind = "@package_metadata//licenses/spdx:MIT",
)
```

### `curl AND MIT`: `curlimages/curl`

`curl` is an SPDX identifier:

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_conjunction.bzl", "license_conjunction")

license_conjunction(
    name = "license",
    licenses = [":curl", ":mit"],
)

license(name = "curl", kind = "@package_metadata//licenses/spdx:curl")
license(name = "mit", kind = "@package_metadata//licenses/spdx:MIT")
```

### `MIT AND (MIT OR Unlicense)`

From a Dockerfile in `orka-agents/orka`. `MIT` appears twice, so it needs two targets:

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

### `LicenseRef-Proprietary`

```starlark
load("@package_metadata//licenses/rules:license_kind.bzl", "license_kind")

license_kind(
    name = "proprietary_kind",
    full_name = "Proprietary",
    identifier = "LicenseRef-Proprietary",
)
```

with a `license` on `:proprietary_kind` and the file that has the terms as `text`.

## Examples

### Published images

The labels, manifest annotations and index annotations of 103 images (45 Docker official
images, 37 other Docker Hub images and 21 GHCR images, tag `latest`, linux/amd64). 17
more were requested and not found. 32 carry the license key.

| Case | Example | Where |
| :--- | :------ | :---- |
| Single identifier | `jenkins/jenkins` `MIT`; `caddy` `Apache-2.0`; `hashicorp/terraform` `BUSL-1.1`; `vaultwarden/server` `AGPL-3.0-only` | config |
| `AND` | `curlimages/curl` `curl AND MIT` | config |
| Deprecated identifier | `mariadb` `GPL-2.0`; `adguard/adguardhome` `GPL-3.0`; `mealie` `AGPL-3.0` | config |
| Not SPDX | `prom/prometheus` `Apache License 2.0` (also `prom/node-exporter`, `ghcr.io/prometheus/prometheus`) | config |
| `NOASSERTION` | `open-webui/open-webui` | config |
| Manifest annotation only | `gitea/gitea` `MIT` | manifest |
| All three places | `nginxinc/nginx-unprivileged`, `cloudnative-pg` `Apache-2.0` | config, manifest, index |
| Config and index | `apache/airflow`, `astral-sh/uv` `Apache-2.0` | config, index |
| No license | `python:3.12-slim`, 42 of the 45 official images | |
| Other keys | `io.artifacthub.package.license` (2 images), `com.redhat.license_terms` (2) | config |

`OR`, `WITH`, parentheses and `LicenseRef-` do not occur in these 103 images. They occur
in Dockerfiles.

### Values in Dockerfiles

Label values from Dockerfiles and `docker-bake.hcl` files on GitHub (code search). They
are what authors wrote, which can differ from what was published.

| Case | Example | Repository |
| :--- | :------ | :--------- |
| `OR` | `MIT OR Apache-2.0` | `typst-community/tytanic` |
| `OR` | `BSD-3-Clause OR Apache-2.0` | `isce-framework/sweets` |
| `AND` | `Apache-2.0 AND LGPL-3.0-only AND GPL-3.0-only` | `home-ops/librespeed-exporter` |
| `WITH` | `GPL-2.0-only WITH Classpath-exception-2.0` | `boxcutter/oci` |
| Parentheses | `MIT AND (MIT OR Unlicense)` | `orka-agents/orka` |
| `LicenseRef-` | `LicenseRef-Proprietary` | `danezi/truck-loading-optimizer` |
| `LicenseRef-` in an expression | `Unlicense AND GPL-3.0-or-later AND LicenseRef-Cambrian-Open-License-Agreement` | `frapercan/PROTEA` |
| Invalid | `LicenseRef-VPL WITH AGPL-3.0-only` (the part after `WITH` is a license, not an exception) | `unattended-backpack/petros` |
| Not SPDX | `Apache License 2.0`, `GNU Affero General Public License v3.0`, `GPL v2.0`, `MIT+APACHE_2.0` | several |
| A URL | `https://github.com/john-lazarus/dropbox-consumer/blob/main/LICENSE` | `john-lazarus/dropbox-consumer` |
| A variable | `${LICENSE}`, `$IMAGE_LICENSE`, `{{LICENSE}}` | many |

A variable is filled in at build time (`docker/metadata-action` uses the repository's
license), so read the published image and not the Dockerfile.

## Caveats

- A label describes the image as the author sees it. Base images and installed packages
  have their own licenses.
- Look in all three places. `gitea/gitea` has the license only as a manifest annotation,
  and a tool that reads only config labels misses it.
- In a multi-platform image the label can be on the index, on a manifest or in the
  config of one platform, and the values can differ.
- Values drift from SPDX: `Apache License 2.0`, `GPL-3.0` (deprecated) and `NOASSERTION`
  all occur on popular images.
