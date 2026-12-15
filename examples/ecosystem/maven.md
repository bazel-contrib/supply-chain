# Java (Maven POM)

Status of the facts below: the Guava 33.4.8-jre POMs were fetched from Maven
Central. `mvn` was not run. Statements marked *(from memory)* were not checked.

## Where an artifact declares its license

`pom.xml`, element `<licenses>`. There is **no SPDX identifier**. The module POM
of `guava` 33.4.8-jre has no `<licenses>` at all. It inherits them from its
parent `guava-parent`, whose POM declares:

```xml
<licenses>
  <license>
    <name>Apache License, Version 2.0</name>
    <url>http://www.apache.org/licenses/LICENSE-2.0.txt</url>
    <distribution>repo</distribution>
  </license>
</licenses>
```

| Element | Meaning |
| :------ | :------ |
| `<name>` | Free text. Not normalized. |
| `<url>` | Where the text is. Often the only reliable hint. |
| `<distribution>` | `repo` or `manual`. |
| `<comments>` | Free text. |

Points *(from memory)*:

- Several `<license>` elements are conventionally a choice between them (`OR`),
  but the format does not say so. Confirm with the project.
- A POM inherits `<licenses>` from its `<parent>`. Verified: Guava's module POM
  has none of its own, and the parent has the block above.
- The license files are in the jar, typically under `META-INF/` (for example
  `META-INF/LICENSE`).

## Introspecting an artifact

```sh
mvn help:effective-pom -f pom.xml | grep -A8 '<licenses>'     # after inheritance
mvn dependency:get -Dartifact=<group>:<artifact>:<version>     # fetch the artifact and its POM
unzip -l <artifact>-<version>.jar | grep -i 'licen\|notice'    # files in the jar
```

The POM sits next to the jar on the repository at
`<group path>/<artifact>/<version>/<artifact>-<version>.pom`. Maven Central also
serves `<artifact>-<version>-sources.jar`. Unzip jars into an empty directory of
their own.

## Mapping to targets

The `<name>` must be translated to SPDX by hand. Match the name or the URL
against the SPDX list, then compare the license text with the SPDX text.

### Apache License, Version 2.0: Guava

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")

license(
    name = "license",
    kind = "@package_metadata//licenses/spdx:Apache-2.0",
    text = "LICENSE",  # a file of the sources jar or the repository
)
```

Declare a `purl` of type `maven` for the artifact:
`pkg:maven/com.google.guava/guava@<version>`.

### Several `<license>` elements

When the project confirms a choice, use a `license_disjunction` of one `license`
per element. When it says all of them apply, use a `license_conjunction`. Do not
guess from the POM alone.

## Pitfalls

- Names such as `The Apache Software License, Version 2.0`, `Apache 2` and
  `ASL 2.0` all mean `Apache-2.0`. Names with no match (`GPL with Classpath
  exception`) need judgement: `GPL-2.0-only WITH Classpath-exception-2.0` is the
  usual SPDX form, but check the file.
- A POM can omit `<licenses>` altogether, and then only the files in the jar or
  the repository say anything.
- Shaded or fat jars contain other projects' classes with their own licenses.
