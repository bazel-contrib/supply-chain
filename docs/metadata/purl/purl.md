<!-- Generated with Stardoc: http://skydoc.bazel.build -->

Module defining utils for [purl](https://github.com/package-url/purl-spec)s.

<a id="purl.bazel"></a>

## purl.bazel

<pre>
load("@package_metadata//purl:purl.bzl", "purl")

purl.bazel(<a href="#purl.bazel-name">name</a>, <a href="#purl.bazel-version">version</a>, <a href="#purl.bazel-registry">registry</a>)
</pre>

Defines a `purl` for a Bazel module.

This is typically used to construct `purl` for `package_metadata` targets in
Bazel modules.

This is **NOT** supported in `WORKSPACE` mode.

Example:

```starlark
load("@package_metadata//purl:purl.bzl", "purl")

package_metadata(
    name = "package_metadata",
    purl = purl.bazel(module_name(), module_version()),
    attributes = [
        # ...
    ],
    visibility = ["//visibility:public"],
)
```


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="purl.bazel-name"></a>name |  The name of the Bazel module. Typically [module_name()](https://bazel.build/rules/lib/globals/build#module_name).   |  none |
| <a id="purl.bazel-version"></a>version |  The version of the Bazel module. Typically [module_version()](https://bazel.build/rules/lib/globals/build#module_version). May be empty or `None`.   |  none |
| <a id="purl.bazel-registry"></a>registry |  The URL of the registry that hosts the Bazel module. Defaults to https://bcr.bazel.build.   |  `"https://bcr.bazel.build"` |

**RETURNS**

The `purl` for the Bazel module (e.g. `pkg:bazel/foo` or
  `pkg:bazel/bar@1.2.3`).


<a id="purl.builder"></a>

## purl.builder

<pre>
load("@package_metadata//purl:purl.bzl", "purl")

purl.builder()
</pre>

Creates a fluent builder for constructing Package URLs (PURLs).

The builder provides a chainable interface for constructing PURLs according to
the [Package URL specification](https://github.com/package-url/purl-spec).

The `type` and `name` fields are required. All components are validated and
normalized according to the PURL spec. Components are automatically percent-encoded
where necessary, and qualifiers are sorted lexicographically in the output.

For a list of supported PURL types and their specifications, see:
https://github.com/package-url/purl-spec/blob/main/purl-types-index.json

Example - Simple PURL:

```starlark
load("@package_metadata//purl:purl.bzl", "purl")

my_purl = (purl.builder()
    .type("npm")
    .name("foobar")
    .version("12.3.1")
    .build())
# Result: pkg:npm/foobar@12.3.1
```

Example - Maven with namespace and qualifiers:

```starlark
load("@package_metadata//purl:purl.bzl", "purl")

my_purl = (purl.builder()
    .type("maven")
    .namespace("org.apache.xmlgraphics")
    .name("batik-anim")
    .version("1.9.1")
    .add_qualifier("classifier", "sources")
    .add_qualifier("repository_url", "https://repo.spring.io/release")
    .build())
# Result: pkg:maven/org.apache.xmlgraphics/batik-anim@1.9.1?classifier=sources&repository_url=https:%2F%2Frepo.spring.io%2Frelease
```

Example - Golang with namespace and subpath:

```starlark
load("@package_metadata//purl:purl.bzl", "purl")

my_purl = (purl.builder()
    .type("golang")
    .namespace("google.golang.org")
    .name("genproto")
    .version("abcdedf")
    .subpath("googleapis/api/annotations")
    .build())
# Result: pkg:golang/google.golang.org/genproto@abcdedf#googleapis/api/annotations
```



**RETURNS**

A builder object with chainable methods:

  - `type(type_name)`: Sets the package type (required). Must be lowercase ASCII.
  - `namespace(namespace)`: Sets the namespace (optional). String with segments separated by '/'.
  - `name(name)`: Sets the package name (required).
  - `version(version)`: Sets the package version (optional).
  - `add_qualifier(name, value)`: Adds a qualifier (optional, repeatable).
    Key must start with ASCII letter and contain only lowercase letters,
    numbers, '.', '-', '_'.
  - `subpath(subpath)`: Sets the subpath (optional). String with segments separated by '/'.
  - `disable_checks()`: Disables validation and normalization of the PURL.
  - `build()`: Validates, normalizes, and constructs the final PURL string.
    Performs both general and type-specific validation and normalization.
    Fails if validation errors occur.


<a id="purl.parse"></a>

## purl.parse

<pre>
load("@package_metadata//purl:purl.bzl", "purl")

purl.parse(<a href="#purl.parse-value">value</a>)
</pre>

Parses a PURL string into normalized components.

The parsing flow implements ECMA-427 1st edition, December 2025,
§5.6 "Rules for each PURL component".

See https://ecma-international.org/wp-content/uploads/ECMA-427_1st_edition_december_2025.pdf

It parses the components in reverse order of their appearance in the PURL
string: parsing right to left avoids ambiguity between the separators of the
components.


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="purl.parse-value"></a>value |  The PURL string to parse.   |  none |

**RETURNS**

A tuple of (purl_components, error). On success, error is `None` and
  `purl_components` is a [dict](https://bazel.build/rules/lib/core/dict)
  with the normalized, percent-decoded components of the PURL:

  - `type`: The package type (e.g., `npm`). Always present.
  - `namespace`: The namespace, with segments joined by '/' (e.g.,
    `org.apache.xmlgraphics`), or `None`.
  - `name`: The package name. Always present.
  - `version`: The version (e.g., `1.9.1`), or `None`.
  - `qualifiers`: A dict of qualifier key-value pairs, or `None`.
  - `subpath`: The subpath, with segments joined by '/' (e.g.,
    `googleapis/api/annotations`), or `None`.

  On failure, `purl_components` is `None` and `error` is a message
  describing why `value` is not a valid PURL.


<a id="purl.vers.contains"></a>

## purl.vers.contains

<pre>
load("@package_metadata//purl:purl.bzl", "purl")

purl.vers.contains(<a href="#purl.vers.contains-vers">vers</a>, <a href="#purl.vers.contains-version">version</a>)
</pre>

Tells whether a version is within a vers range.

**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="purl.vers.contains-vers"></a>vers |  The range, see `parse`.   |  none |
| <a id="purl.vers.contains-version"></a>version |  The version to test, as it appears in a purl (decoded).   |  none |

**RETURNS**

A tuple of (matches, error). On success, error is None.


<a id="purl.vers.parse"></a>

## purl.vers.parse

<pre>
load("@package_metadata//purl:purl.bzl", "purl")

purl.vers.parse(<a href="#purl.vers.parse-vers">vers</a>)
</pre>

Parses and validates a vers range.

The range must be canonical: constraints are sorted by version, versions are
unique, and no whitespace or explicit '=' is present.


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="purl.vers.parse-vers"></a>vers |  The range, e.g. `vers:semver/>=1.0.0\|<2.0.0`.   |  none |

**RETURNS**

A tuple of (range, error). On success, error is None and range is a
  struct with `type` and `constraints`, a list of `(comparator, version)`
  tuples where the comparator is one of `=`, `!=`, `<`, `<=`, `>`, `>=`
  or `*`, and the version is percent-decoded.


