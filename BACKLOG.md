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
- [ ] **Configurable global shortcut** — the hot key wins over apps that bind
      Cmd+Shift+V themselves, so a browser's paste without formatting is out of
      reach while wklejam runs (to verify)
- [ ] **Paste on keyboard layouts that move V** — the posted Cmd+V may press the
      wrong key on Dvorak and similar, to verify
- [ ] **Signing and notarization** — drops the first-launch quarantine step
      ([RELEASING.md](docs/RELEASING.md))
- [ ] **Homebrew cask** — in the `homebrew-tap` repo, once releases are signed
- [ ] **Formatted preview** — show a card's formatting; needs HTML sanitising
      and blocking remote loads in the webview
- [ ] **Image source link** — keep the `src` of the `<img>` a browser's Copy
      Image puts on the pasteboard, so an image card opens it with o and search
      finds its host; it is the image file, not the page, and `data:` or `blob:`
      sources have none (to verify live)

## Not planned

<!-- Rejected ideas, each with the reason and date, so they aren't
pitched again: "- **Idea** — why not (YYYY-MM-DD)." -->

- **Edit snippet text in an outside editor** — it would write the text
  unencrypted to a temporary file outside the database (2026-12-02).
