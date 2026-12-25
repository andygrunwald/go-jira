# Instructions for coding agents

## Changelog

Always update [CHANGELOG.md](CHANGELOG.md) in the same pull request as your change.

* Add one line per change to the section of the next version, which is marked as `UNRELEASED`. Never change the sections of released versions.
* Use the matching heading: Breaking changes, Features, Bug Fixes, API-Endpoints or Other.
* Describe what changes for users of the library, not how the code changed.
* Start the line with `Cloud/<Service>:` or `On-Premise/<Service>:` if only one of the two clients changes.
* Link the pull request or the issue at the end of the line.
* For breaking changes, update [MIGRATE.md](MIGRATE.md) as well.

Changes that users don't notice, like CI updates or typo fixes in comments, don't need an entry.
