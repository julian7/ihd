# I Have Done: tool to write changelogs

This CLI can help you make awesome CHANGELOGs, in the [Keep a Changelog](https://keepachangelog.com/) fashion.

## Features

### Record entries

In its simplest usage form, you can record changelog entries:

```
$ ihd --type Added --severity patch "A very cool feature"
.changes/unreleased/20260813181242-a-very-cool-feature.yaml

$ cat .changes/unreleased/20260813181242-a-very-cool-feature.yaml
message: A very cool feature
type: Added
severity: patch
author: Balazs Nagy <julsevern@gmail.com>
```

By default, changelog entries of unreleased versions are stored under `.changes/unreleased` folder, what should be kept in version control. The command doesn't modify CHANGELOG.md, therefore it won't track an `Unreleased` section to avoid merge conflicts.

### Propose new version

Based on previous versions and unreleased changes, `ihd` can suggest the next version number, following basic [Semantic Versioning](https://semver.org/) rules:

- if the highest severity is patch, increase patch version
- if the highest severity is minor, increase minor version
- if the highest severity is major, increase major version

A revision number builder, similar to `git describe`, is available in command line:

```
$ ihd next-version
v0.1.1-pending-ccac755-dirty
```

- It takes the previous version (in our example, it's v0.1.0),
- increases the version number by suggestion rules,
- adds `-pending-<sha>` stating that the next version is pending, and the git version is at `<sha>`,
- adds `-dirty` to show there are uncommitted changes in the repo.

### CI check to check whether there is a new changelog entry for the pull request

Continuous Integration can check whether every PR is coming with a changelog entry:

```
$ ihd check --base <commit-ish>
ihd: no new changelog fragment found under .changes/unreleased since <commit-ish>; run 'ihd -k <type> -s <severity> "message"'
```

The command returns with failure, if there are no files appeared in git history since the base commit. With the option `--allow-empty`, the command will return success (0) even if no changelog entries were added.

This subcommand detects `--base` from Github Actions' `$GITHUB_BASE_REF`, Gitlab CI's `$CI_MERGE_REQUEST_TARGET_BRANCH_NAME`, or Forgejo's `$FORGEJO_BASE_REF`.

### Release

`ihd release` subcommand consumes all entries in `.changes/unreleased`, and adds a new subsection to `CHANGELOG.md` with the appropriate categorization. It prints the version number.

Dry run mode just prints the section which should've been added to the changelog:

```
$ ihd release --dry-run
## [v0.1.1] - August 13, 2026

### Added

- A very cool feature

[v0.1.1]: https://github.com/org/repo/releases/tag/v0.1.1
```

There is a way to add a global section to the release:

```
$ ihd release --dry-run --message "Release edition"
## [v0.1.1] - August 13, 2026

Release edition

### Added

- A very cool feature

[v0.1.1]: https://github.com/org/repo/releases/tag/v0.1.1
```

When no changes are flagged, the standard message, "No notable changes" appear in the global section by default.

### Extract latest changelog section

Usually, release process might require the changelog section of the latest release, but it usually happens later than when CHANGELOG.md modification happens. Therefore, a tool is needed which can extract the already rendered section, with link URL from the bottom of the file.

```
$ ihd release --message "Release edition"
v0.1.1
$ ihd latest
## [v0.1.1] - August 13, 2026

Release edition

### Added

- A very cool feature

[v0.1.1]: https://github.com/org/repo/releases/tag/v0.1.1
```

This is meant to feed release notes to tools like goreleaser, which accepts a `--release-notes=FILE`
flag to use instead of building its own commit-based changelog:

```
$ goreleaser release --clean --release-notes=<(ihd latest)
```

## Configuration

There are tuneables in configuration, which can make your life easier. The configuration file is detected from the following places in the repo, in the following order:

- `.ihd.yaml`
- `.ihd.yml`
- `ihd.yaml`
- `ihd.yml`
- `.changes/config.yaml`
- `.changes/config.yml`
- `.config/ihd.yaml`
- `.config/ihd.yml`

Configuration file settings:

- changelog_path: path to the changelog file. Default: `CHANGELOG.md`.
- changes_dir: directory holding pending changelog fragments (with an `unreleased` subdirectory). Default: `.changes`. Note: configuration file discovery happens before reading the configuration, therefore configuration cannot be placed into non-default `changes_dir`.
- date_format: the way release date is recorded in Changelog, in golang standard library [time](https://pkg.go.dev/time) format. Default: "January 2, 2006".
- default_base_version: the very first (not released) version number. Default: `v0.0.0`.
- empty_release_message: this is what's written by default, if there are no unreleased changes recorded. It can be overwritten with `ihd release --message` option, but in that case, the message will be unconditionally visible. Default: "No notable changes".
- type_heading_template: to allow slightly different rendering of change types like "Added", that line's formatting can be modified. Default: `### {type}` (replacing `{type}` with the capitalized name). Example: `**{type}**:`.
- preamble: Preamble section of a new `CHANGELOG.md` file. By default, it contains [Keep a Changelog](https://keepachangelog.com/) preamble.
- release_link_template: link to the released tag in version control. Default is empty, suggested: `https://github.com/ORG/REPO/releases/tag/{version}` (replacing `{version}` with the appropriate release).

## How `ihd` fares compared to `changie`?

- Scope: `changie` is far more configurable and feature-rich, while `ihd` is a minimal, opiniated tool
- Versioning logic: `ihd` has a semver bumping built-in, while `changie` leaves this more manual
- Tooling and integration: `ihd` provides `next-version` command, similar to `git describe` to display current version information; it also supports CI checks to verify a pull request also has a changelog entry

Overall, `changie` offers better integrations to various tools, while `ihd` is a minimal, more disciplined solution.
