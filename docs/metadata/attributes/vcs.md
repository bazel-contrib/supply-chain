<!-- Generated with Stardoc: http://skydoc.bazel.build -->

Declares the package version control attribute.

<a id="vcs"></a>

## vcs

<pre>
load("@package_metadata//attributes:vcs.bzl", "vcs")

vcs(*, <a href="#vcs-name">name</a>, <a href="#vcs-url">url</a>, <a href="#vcs-tags">tags</a>, <a href="#vcs-visibility">visibility</a>)
</pre>

Declares the version control repository a package comes from.

Use it for a dependency fetched from a repository, and also for a
component built from sources of your own organization: it needs no `purl`
qualifier, so it works whatever the package URL is. This is typically
passed to the `attributes` of a `package_metadata` target.

Usage:

```starlark
load("@package_metadata//attributes:vcs.bzl", "vcs")

vcs(
    name = "vcs",
    url = "git+https://github.com/acmecorp/coyote.git@9c21e8229f8052c43d71313a07bb208b5db706f4",
)
```

Format: the `PackageAttributeInfo` kind is `build.bazel.attribute.vcs`;
its JSON object has a single `url` field. SBOM generators report it as is,
as a `vcs` external reference (CycloneDX `externalReferences`, SPDX 3.0.1
`externalRef`).


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="vcs-name"></a>name |  A unique name for this target.   |  none |
| <a id="vcs-url"></a>url |  Required. Location of the repository. It is reported unchanged, so it can carry the version control system and the revision the package was taken at, for example `git+https://host/org/repo.git@<commit>` (the syntax pip uses for VCS URLs). It must not embed a password.   |  none |
| <a id="vcs-tags"></a>tags |  A list of arbitrary tags to apply to this target.   |  `None` |
| <a id="vcs-visibility"></a>visibility |  The visibility of this target.   |  `None` |


