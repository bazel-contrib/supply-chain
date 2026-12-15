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

## Examples by case

POMs hold no identifiers, so there is nothing to scan for. These are hand-picked
POMs, read from Maven Central on 2026-12-14. They show the shapes that occur.

| Shape | Example |
| :---- | :------ |
| One `<license>`, a clear name | `guava-parent` 33.4.8-jre: `Apache License, Version 2.0` |
| Two `<license>` elements | `h2` 2.3.232: `MPL 2.0` and `EPL 1.0`; `jetty-project` 12.0.16: `Eclipse Public License - Version 2.0` and `Apache Software License - Version 2.0` |
| An SPDX-like name inside | `jakarta.ws.rs-api` 3.1.0: `EPL-2.0` and `GPL-2.0-with-classpath-exception` (a deprecated SPDX id) |
| The relationship only in free text | `com.sun.mail:all` 1.6.2: name `CDDL/GPLv2+CE`, `<comments>` `CDDL or GPL version 2 plus the Classpath Exception` |
| An exception in the name | `javax.servlet-api` 4.0.1: `CDDL + GPLv2 with classpath exception` |
| A custom license | `bcprov-jdk18on` 1.80: `Bouncy Castle Licence`; `ojdbc8` 23.5.0.24.07: `Oracle Free Use Terms and Conditions (FUTC)` |
| No `<licenses>` in the POM itself | `javax.mail` 1.6.2, `slf4j-api` 2.0.17, `logback-classic` 1.5.18, `jetty-server` 12.0.16 (look at the parent POM) |

Several `<license>` elements do not say `AND` or `OR`. `h2` states a choice on its
website, which is not in the POM. The POM of `jakarta.ws.rs-api` lists `EPL-2.0`
and a GPL with exception, and its own documentation describes them as
alternatives *(from memory)*. Treat the list as unknown until the project
confirms it.

`jakarta.ws.rs-api` as a choice, with the exception written as `WITH`:

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_disjunction.bzl", "license_disjunction")
load("@package_metadata//licenses/rules:license_exception.bzl", "license_exception")

license_disjunction(
    name = "license",  # EPL-2.0 OR (GPL-2.0-only WITH Classpath-exception-2.0)
    licenses = [":epl", ":gpl_classpath"],
)

license(
    name = "epl",
    kind = "@package_metadata//licenses/spdx:EPL-2.0",
    text = "LICENSE.md",  # check the file name in the jar
)

license(
    name = "gpl_classpath",
    exception = ":classpath_exception",
    kind = "@package_metadata//licenses/spdx:GPL-2.0-only",
    text = "LICENSE.md",
)

license_exception(
    name = "classpath_exception",
    kind = "@package_metadata//licenses/spdx:classpath-exception-2.0",
    text = "LICENSE.md",
)
```

The deprecated `GPL-2.0-with-classpath-exception` of the POM is a single
identifier in the SPDX list that means `GPL-2.0-only WITH Classpath-exception-2.0`.
Use the replacement shown, as the SPDX list recommends.

## Pitfalls

- Names such as `The Apache Software License, Version 2.0`, `Apache 2` and
  `ASL 2.0` all mean `Apache-2.0`. Names with no match (`GPL with Classpath
  exception`) need judgement: `GPL-2.0-only WITH Classpath-exception-2.0` is the
  usual SPDX form, but check the file.
- A POM can omit `<licenses>` altogether, and then only the files in the jar or
  the repository say anything.
- Shaded or fat jars contain other projects' classes with their own licenses.
