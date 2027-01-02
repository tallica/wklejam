# Changelog

All notable changes to this project are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project
adheres to [Semantic Versioning](https://semver.org/).

Commit types map to sections as described in
[CONTRIBUTING.md](CONTRIBUTING.md#commits).

Entries are curated, not a dump of the git log: one line each, leading with what
the user sees or does differently, under 25 words. Internals and refactors don't
get an entry.

## [Unreleased]

### Added

- Right-click a label's tab to rename it in place or delete it, after a
  confirmation.
- New label…, on a right-click of the tab row, makes a label without picking a
  card first.
- Choose a label's colour from the menu on its tab.

## [0.6.0] - 2026-12-31

### Added

- Right-click a card for a menu of its actions, from pasting and pinning to
  editing and deleting, each with its key.

### Changed

- Cards load their pictures and site icons as they come near view, so a long
  history of images opens lighter and fewer sites are contacted.

### Fixed

- Selecting the first card by hand no longer holds the selection there; the
  panel opens on the newest card after a copy.
- Pressing Enter right after typing a search pastes the first match, not a card
  from before the search.
- Keys pressed in quick succession act one after another: two deletes remove two
  cards, and a second Enter no longer pastes twice.
- A copy is no longer missed when wklejam checks the clipboard while another app
  is still writing to it.
- Image files left behind by a crash are removed 30 days after they are found.
- Site icons appear as soon as Show site icons is turned on, and come back after
  wklejam was started offline.
- Code cards keep their colours, and files cards their size, when the list
  updates, such as after a copy or a pin.

### Security

- Words of deleted, edited and pruned cards no longer linger in the encrypted
  search index; the first launch clears those already there.

## [0.5.1] - 2026-12-29

### Fixed

- The panel's bottom corners are square, so the window or desktop behind no
  longer shows at the screen's edge.

## [0.5.0] - 2026-12-29

### Added

- Start at login, in the menu, opens wklejam when you log in to your Mac; it is
  off until turned on.

## [0.4.0] - 2026-12-29

### Added

- The … button or m opens wklejam's menu in the panel, with everything the menu
  bar icon offers.
- Show menu bar icon, in the menu, hides the icon; opening wklejam again shows
  the panel.
- About wklejam, in the menu, shows the version, with a link to the project.

## [0.3.1] - 2026-12-29

### Fixed

- The panel opens with its current cards, instead of briefly showing how it
  looked before and redrawing.

## [0.3.0] - 2026-12-06

### Added

- Cmd+Shift+Enter in the edit form keeps the edited text as a new card, leaving
  the original as it was.

### Changed

- e edits a card's text without making it a snippet, and Cmd+Enter replaces that
  text; on a snippet, e still opens the snippet form.

## [0.2.0] - 2026-12-02

### Added

- The snippet form edits the text too, for a snippet or a card being saved as
  one; Cmd+Enter saves.
- The panel grows taller while the snippet form is open, giving the text room.
- Create a snippet from scratch with n or the + button after the tabs; text
  already in history becomes that snippet.
- e opens the snippet form too, to edit the selected card.

## [0.1.0] - 2026-12-02

### Added

- Records text and images copied in any app, keeping the last 1,000 unpinned,
  unlabelled cards; password-manager items are skipped.
- Text copied with its formatting from an app that also adds a picture of the
  selection is recorded as text, not an image.
- Cmd+Shift+V opens a panel of clipboard history cards along the bottom of the
  screen; arrow keys move between cards.
- The panel reopens on the card you selected, else on the newest; Esc goes back
  to the first card before it hides the panel.
- Enter pastes the chosen card into the app you were in; Shift+Enter or Cmd+C
  only copies. Pasting needs Accessibility permission.
- Text copied with formatting pastes with it and shows Formatted on its card;
  Option+Enter, Option+Cmd+1…9 or Option+double-click paste it as plain text.
- Files copied in Finder are recorded too, their cards listing each file's icon,
  name and folder; choosing one copies or pastes the files themselves.
- Press / in the panel to search history.
- Group cards under labels with l and switch tabs with Tab, or ] and [; Pinned
  lists pinned cards that are not snippets.
- Save a card as a snippet with s, giving it a title and a language for syntax
  highlighting.
- Click the pin or snippet mark on a card to unpin it.
- Click a card to select it and double-click to paste it; the scroll wheel moves
  along the strip and clicking a tab shows it.
- A card holding only a web address shows its site in bold above the path; o or
  Cmd+click opens it in the browser.
- A card holding only a colour value, such as #ff8800 or oklch(0.7 0.18 55),
  shows a swatch of it.
- Show site icons in the menu bar item, off by default, gives link cards their
  site's icon, fetched from the site.
- Each card's header shows the icon of the app it was copied from, on a band in
  that icon's colour.
- The panel has a frosted-glass background.
- Short text shows in a larger type on its card.
- Text cards show how many characters they hold, and files cards the files'
  total size.
- Text too long for its card fades out at the bottom instead of being cut off.
- The selected card is ringed in the accent colour.
- The app and its menu bar item have their own icon, a stack of cards.

### Security

- Clipboard history, its search index and images are encrypted on disk with a
  key kept in the login Keychain.

[Unreleased]: https://github.com/tallica/wklejam/compare/v0.6.0...master
[0.6.0]: https://github.com/tallica/wklejam/compare/v0.5.1...v0.6.0
[0.5.1]: https://github.com/tallica/wklejam/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/tallica/wklejam/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/tallica/wklejam/compare/v0.3.1...v0.4.0
[0.3.1]: https://github.com/tallica/wklejam/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/tallica/wklejam/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/tallica/wklejam/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/tallica/wklejam/releases/tag/v0.1.0
