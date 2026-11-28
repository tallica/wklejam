# Backlog

Ideas and follow-up work not yet scheduled. Not a roadmap or a commitment.

Actionable items are checkboxes: `- [ ] **Title** — why it matters`. Delete one
when it lands; what shipped belongs in CHANGELOG.md and the docs. Keep any
decision it records as a plain bullet: plain bullets are context or decisions,
not work. An idea that needs more than a paragraph gets its own file in
[backlogs/](backlogs/) and a one-line item here linking to it.

## Next

## Later

- [ ] **iCloud sync** — history and snippets on every Mac; needs signing and
      CloudKit, and the schema already carries the ids and tombstones it needs
      ([architecture](docs/ARCHITECTURE.md))
- [ ] **Settings window** — change `history.limit`, the shortcut and launch at
      login without `sqlite3`
- [ ] **Configurable global shortcut** — for apps that bind Cmd+Shift+V
      themselves; whether the hot key wins over them is to verify (manual check
      7 in [DEVELOPMENT.md](docs/DEVELOPMENT.md))
- [ ] **Paste on keyboard layouts that move V** — the posted Cmd+V may press the
      wrong key on Dvorak and similar, to verify
- [ ] **Mouse on cards** — click to choose, scroll the strip; keys only today
- [ ] **Rich text and file references** — record more than plain text and PNG
- [ ] **Signing and notarization** — drops the first-launch quarantine step
      ([RELEASING.md](docs/RELEASING.md))
- [ ] **Homebrew cask** — in the `homebrew-tap` repo, once releases are signed

## Not planned

<!-- Rejected ideas, each with the reason and date, so they aren't
pitched again: "- **Idea** — why not (YYYY-MM-DD)." -->
