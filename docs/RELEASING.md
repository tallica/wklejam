# Releasing

How a version of wklejam is cut. CHANGELOG.md is the source of truth: the
release notes are its section for the tag, and `make release-notes` refuses a
tag without one, so a release never goes out with empty notes.

## When

Suggest a release once `## [Unreleased]` has built up enough to be worth a
version, not after every fix.

## Version

[SemVer](https://semver.org/). Choose the bump from `[Unreleased]`:

- **major**: a breaking change, a new required setting, a removed flag or API
  (pre-1.0, this is a minor bump instead).
- **minor**: new features, flags or settings.
- **patch**: fixes only.

## Steps

1. `git fetch -q` and confirm `master` is clean and up to date with its remote.
2. `make check` passes.
3. In CHANGELOG.md, rename `## [Unreleased]` to `## [X.Y.Z] - YYYY-MM-DD`, add a
   fresh empty `## [Unreleased]` above it, and tidy the entries (merge
   duplicates, rewrite lines a later change superseded).
4. Update the links at the bottom:
   ```
   [Unreleased]: https://github.com/tallica/wklejam/compare/vX.Y.Z...master
   [X.Y.Z]: https://github.com/tallica/wklejam/compare/vPREV...vX.Y.Z
   ```
   For the first release, `[X.Y.Z]` points at
   `https://github.com/tallica/wklejam/releases/tag/vX.Y.Z`.
5. Check the notes: `make release-notes TAG=vX.Y.Z`.
6. Commit only CHANGELOG.md: `chore(release): vX.Y.Z`.
7. Tag: `git tag -a vX.Y.Z -m "vX.Y.Z"`.
8. **Stop and ask** before pushing: `git push && git push origin vX.Y.Z`.

Pushing the tag publishes the release: CI runs the checks on the tagged commit
on a macOS runner and, only if they all pass, runs `make package` and creates
the GitHub release with these notes. `make package` builds the same files
locally, to try a release before tagging.

## File names

Files attached to a release are named `<name>_<version>_<os>_<arch>.<ext>`:
lowercase, joined by underscores, without the tag's leading `v`. A macOS app
uses `macos` as its OS; command-line binaries keep Go's `darwin`. Only a
universal binary leaves out the arch.

## Downstream

Once the release is out, set `version` and `sha256` in `Casks/wklejam.rb` in the
[homebrew-tap](https://github.com/tallica/homebrew-tap) repo, with the checksum
from the release's `checksums.txt`; until then `brew upgrade` stays on the
version before.

## What a release holds

- `wklejam_X.Y.Z_macos.zip`: `Wklejam.app`, one universal binary for Apple
  silicon and Intel, with LICENSE and THIRD_PARTY_NOTICES.md in its
  `Contents/Resources/`.
- `checksums.txt`: the zip's SHA-256.

The app is ad-hoc signed, not signed with a Developer ID or notarized, so
Gatekeeper blocks its first launch from a download. The ways past that are in
[README.md](../README.md#install), both to verify on a downloaded release.
