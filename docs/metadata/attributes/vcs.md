<!-- Generated with Stardoc: http://skydoc.bazel.build -->

Declares the package version control attribute.

<a id="vcs"></a>

## vcs

<pre>
load("@package_metadata//attributes:vcs.bzl", "vcs")

vcs(*, <a href="#vcs-name">name</a>, <a href="#vcs-url">url</a>, <a href="#vcs-revision">revision</a>, <a href="#vcs-type">type</a>, <a href="#vcs-tags">tags</a>, <a href="#vcs-visibility">visibility</a>)
</pre>

Declares the version control repository a package comes from.

The repository is where the source code of the package is, and `revision`
is the commit it was taken at. Use it for a dependency fetched from a
repository, such as the one given to `git_repository`, and also for a
component built from sources of your own organization: it needs no `purl`
qualifier, so it works whatever the package URL is. This is typically
passed to the `attributes` of a `package_metadata` target.

Usage:

```starlark
load("@package_metadata//attributes:vcs.bzl", "vcs")

vcs(
    name = "vcs",
    url = "https://github.com/acmecorp/coyote",
    revision = "9c21e8229f8052c43d71313a07bb208b5db706f4",
)
```

Format: the `PackageAttributeInfo` kind is `build.bazel.attribute.vcs`;
its JSON object has `type` and `url`, and includes `revision` only when
set. SBOM generators report it as a `vcs` external reference (CycloneDX
`externalReferences`, SPDX 3.0.1 `externalRef`) whose location is
`<type>+<url>@<revision>`, the syntax pip uses for VCS URLs. The `<type>+`
prefix is left out when the URL already has it, and `@<revision>` when no
revision is set. Neither format has a field for the revision, so it is part
of that location.


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="vcs-name"></a>name |  A unique name for this target.   |  none |
| <a id="vcs-url"></a>url |  Required. Location of the repository, such as the `remote` of `git_repository`. It must not embed a password.   |  none |
| <a id="vcs-revision"></a>revision |  Optional. The commit (or the revision, for the other types) the package was taken at.   |  `None` |
| <a id="vcs-type"></a>type |  The version control system: `git` (the default), `hg`, `svn` or `bzr`.   |  `"git"` |
| <a id="vcs-tags"></a>tags |  A list of arbitrary tags to apply to this target.   |  `None` |
| <a id="vcs-visibility"></a>visibility |  The visibility of this target.   |  `None` |


