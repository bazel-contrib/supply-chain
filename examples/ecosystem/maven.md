# Java (Maven POM)

## Where the license is declared

The `<licenses>` element of `pom.xml`. There are no SPDX identifiers. The `guava-parent`
POM for 33.4.8-jre has:

```xml
<licenses>
  <license>
    <name>Apache License, Version 2.0</name>
    <url>http://www.apache.org/licenses/LICENSE-2.0.txt</url>
    <distribution>repo</distribution>
  </license>
</licenses>
```

The POM reference defines the elements of `<license>`:

| Element | Content |
| :------ | :------ |
| `<name>` | The full legal name of the license. Free text. |
| `<url>` | The official URL of the license text. |
| `<distribution>` | `repo` (may be downloaded from the Maven repository) or `manual`. |
| `<comments>` | Addendum information. |

The reference says the licenses listed are those of the project itself and not of its
dependencies, and that "if multiple licenses are listed, it is assumed that the user
can select any of them, not that they must accept all of them". So several `<license>`
elements are an `OR`.

A POM inherits `<licenses>` from its `<parent>`. The `guava` module POM has none of its
own. `mvn help:effective-pom` prints the POM after inheritance, with the block above.

## Inspecting an artifact

```sh
mvn help:effective-pom -Doutput=effective.xml            # in the directory of the pom
mvn dependency:get -Dartifact=jakarta.ws.rs:jakarta.ws.rs-api:3.1.0
unzip -l ~/.m2/repository/jakarta/ws/rs/jakarta.ws.rs-api/3.1.0/*.jar | grep -i 'licen\|notice'
```

The POM is next to the jar in the repository, at
`<group path>/<artifact>/<version>/<artifact>-<version>.pom`. For
`jakarta.ws.rs-api` 3.1.0 the jar contains `META-INF/LICENSE.md` and
`META-INF/NOTICE.md`. Unzip jars into an empty directory.

## Mapping to targets

`<name>` has to be translated to an SPDX identifier by hand: match the name or the URL
against the SPDX list, then compare the license text with the SPDX text. `purl`:
`pkg:maven/com.google.guava/guava@33.4.8-jre`.

### One license: `guava`

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")

license(
    name = "license",
    kind = "@package_metadata//licenses/spdx:Apache-2.0",
)
```

### Two licenses: `jakarta.ws.rs-api` 3.1.0

The POM lists `EPL-2.0` and `GPL-2.0-with-classpath-exception`. The second is a
deprecated SPDX identifier, replaced by `GPL-2.0-only WITH Classpath-exception-2.0`.
The jar holds one file, `META-INF/LICENSE.md`:

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_disjunction.bzl", "license_disjunction")
load("@package_metadata//licenses/rules:license_exception.bzl", "license_exception")

license_disjunction(
    name = "license",  # EPL-2.0 OR (GPL-2.0-only WITH Classpath-exception-2.0)
    licenses = [":epl", ":gpl_classpath"],
    text = "META-INF/LICENSE.md",
)

license(
    name = "epl",
    kind = "@package_metadata//licenses/spdx:EPL-2.0",
)

license(
    name = "gpl_classpath",
    exception = ":classpath_exception",
    kind = "@package_metadata//licenses/spdx:GPL-2.0-only",
)

license_exception(
    name = "classpath_exception",
    kind = "@package_metadata//licenses/spdx:classpath-exception-2.0",
)
```

`LICENSE.md` has the EPL, GPL and Classpath exception sections in one file, so it is the
`text` of the `license_disjunction`, the fallback of the identifiers without a file of
their own. To attach each section to its identifier, split the file and set `text` on
each target.

### The relationship only in the comments: `com.sun.mail:all` 1.6.2

One `<license>` named `CDDL/GPLv2+CE`, whose `<comments>` say "CDDL or GPL version 2
plus the Classpath Exception". The comment is the only place that states the `OR`.

## Examples

| Shape | Example |
| :---- | :------ |
| One `<license>` | `guava-parent` 33.4.8-jre: `Apache License, Version 2.0` |
| Two `<license>` elements | `h2` 2.3.232: `MPL 2.0` and `EPL 1.0`; `jetty-project` 12.0.16: `Eclipse Public License - Version 2.0` and `Apache Software License - Version 2.0` |
| An SPDX-like name | `jakarta.ws.rs-api` 3.1.0: `EPL-2.0` and `GPL-2.0-with-classpath-exception` |
| Relationship in the comments | `com.sun.mail:all` 1.6.2 |
| An exception in the name | `javax.servlet-api` 4.0.1: `CDDL + GPLv2 with classpath exception` |
| A custom license | `bcprov-jdk18on` 1.80: `Bouncy Castle Licence`; `ojdbc8` 23.5.0.24.07: `Oracle Free Use Terms and Conditions (FUTC)` |
| No `<licenses>` in the POM | `javax.mail` 1.6.2, `slf4j-api` 2.0.17, `logback-classic` 1.5.18, `jetty-server` 12.0.16 (look at the parent POM) |

## Caveats

- A POM can omit `<licenses>`. Then only the files in the jar or the repository say
  anything.
- The name is free text. Do not rely on a string match; read the license file.
