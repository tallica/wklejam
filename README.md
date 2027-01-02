# wklejam

A clipboard manager for macOS. Press Cmd+Shift+V in any app to see what you
copied as a strip of cards, and paste any of it back with the keyboard.

![The panel, with cards from several apps and a snippet](docs/images/panel.png)

- **Keeps** text with its formatting, images, links and copied files.
- **Finds** a card as you type, and groups cards under labels.
- **Saves snippets** with a title and syntax highlighting.
- **Stays private:** the history is encrypted on your Mac, copies that password
  managers mark as secret are skipped, and nothing is sent over the network
  unless you turn on site icons ([SECURITY.md](SECURITY.md#exposure)).

## Status

Early development; expect breaking changes.

## Requirements

macOS 13 Ventura or later. Pasting a chosen card needs Accessibility permission:
choose Allow pasting… in the [menu](#menu) and turn wklejam on in System
Settings > Privacy & Security > Accessibility. Without it, choosing a card
copies it and the panel says so. If pasting stops working after an update, see
[docs/runbooks/paste-does-nothing.md](docs/runbooks/paste-does-nothing.md).

## Install

1. With [Homebrew](https://brew.sh/):

   ```sh
   brew tap tallica/tap
   brew trust --tap tallica/tap
   brew install --cask tallica/tap/wklejam
   ```

   Or download `wklejam_X.Y.Z_macos.zip` from the
   [latest release](https://github.com/tallica/wklejam/releases/latest), unzip
   it and move `Wklejam.app` to `/Applications`. It runs on Apple silicon and
   Intel.

2. The app is not notarized by Apple, so macOS blocks its first launch. Clear
   the download's quarantine flag once:

   ```sh
   /usr/bin/xattr -dr com.apple.quarantine /Applications/Wklejam.app
   ```

   Or try to open it, then choose Open Anyway in System Settings > Privacy &
   Security; on macOS 14 and earlier, Control-click the app and choose Open.

3. Open wklejam.

To build it from source instead, with the tools in
[docs/DEVELOPMENT.md](docs/DEVELOPMENT.md#prerequisites):

```sh
make install
open ~/Applications/Wklejam.app
```

wklejam runs in the background with no Dock icon; its [menu](#menu) opens from
the menu bar icon and from the panel.

The history is encrypted with a key wklejam keeps in the login Keychain
([SECURITY.md](SECURITY.md#exposure)). When macOS asks whether wklejam may use
it, choose Always Allow. A history from a build before encryption is set aside
and a new one starts
([runbooks/history-set-aside.md](docs/runbooks/history-set-aside.md)).

## Usage

Press Cmd+Shift+V in any app to open the panel: a strip of cards along the
bottom of the screen under the pointer, newest first, one per item copied. It
hides again when you choose a card, press Esc or click outside it. Choosing a
card pastes it into the app you were in. The newest 1,000 cards are kept, not
counting pinned and labelled ones, which stay until you delete them.

| Key                         | Action                                                                |
| --------------------------- | --------------------------------------------------------------------- |
| Cmd+Shift+V                 | Show the panel; again while it shows hides it                         |
| Left / Right                | Previous / next card, stopping at the ends                            |
| Cmd+1 … Cmd+9               | Paste the nth card                                                    |
| Option+Cmd+1 … Option+Cmd+9 | Paste the nth card as plain text                                      |
| `/`                         | Search: type to filter the cards by words they start                  |
| Down / Up                   | Leave the search field, keeping its results                           |
| Enter                       | Paste the selected card                                               |
| Option+Enter                | Paste the selected card as plain text                                 |
| Shift+Enter                 | Copy the selected card without pasting it; with Option, as plain text |
| Cmd+C                       | Copy the selected card and hide the panel                             |
| `p`                         | Pin or unpin the selected card; pinned cards are kept                 |
| `l`                         | Open the label picker for the selected card                           |
| `s`                         | Save the selected card as a snippet, or edit a snippet                |
| `e`                         | Edit the selected card's text; on a snippet, like `s`                 |
| `n`                         | New snippet                                                           |
| `m`                         | Open the [menu](#menu)                                                |
| `o`                         | Open the selected card in the browser if it is a URL                  |
| Tab                         | Next tab (All, Pinned, Snippets, then each label); Shift+Tab back     |
| `]` / `[`                   | Next / previous tab, like Tab and Shift+Tab                           |
| Delete / Backspace          | Delete the selected card                                              |
| Esc                         | Clear the search, else select the first card, else hide               |

With the mouse, click a card to select it and double-click it to paste it;
Shift+double-click copies it, Option+double-click pastes it as plain text,
Shift+Option+double-click copies it as plain text, and Cmd+click opens a card
that is a single http or https URL in the default browser. The scroll wheel
moves along the strip, clicking a tab shows it, and the + button after the tabs
opens a new snippet. Right-click or Control-click a card for a menu of the
actions that apply to it, each with its key, or the tab row for the labels'
menu.

Labels group cards: the tabs above the strip show All or the cards under one
label, and Pinned shows the pinned cards that are not snippets. In the picker,
Up and Down move, Enter toggles the label under the cursor or, when a name is
typed, the label of that name or a new one. Cmd+R renames the label under the
cursor to the name typed next, and Cmd+Backspace deletes it from every card. Esc
cancels a rename, else closes the picker. Cards under a label are never pruned.

The tab row's menu has New label…, which types a name after the last tab, and on
a label's tab also Rename…, which turns the tab into a text field, Colour, which
changes the colour of the label's dot on its tab and cards, and Delete…. Enter
or a click elsewhere in the panel saves the name, Esc cancels, and a name
another label has is refused. A new label is on no card yet. Delete… asks first,
then takes the label off every card; Enter confirms and Esc cancels.

A snippet is a card with a title and, optionally, a language. `s` opens a form
for the title, the language and the text, which can be edited before saving.
Enter in the title saves and pins the card, Enter in the text starts a new line,
Cmd+Enter saves from any field, Tab moves to the next field, and Esc cancels.
Edited text drops the card's formatting, so it pastes plain, and a text another
card already holds is refused. `n` or the + button after the tabs opens the same
form empty, to write a snippet from scratch; saving shows it on the Snippets
tab. Saving a text already in history makes that card the snippet, unless it is
one already. A card with a language is shown with syntax highlighting in the
system's light or dark appearance and names the language in its bottom right
corner. The Snippets tab shows the pinned cards that have a title. Unpinning a
snippet takes it off that tab. Clicking a card's pin or snippet mark unpins it,
like `p`.

`e` edits a text card's text without making it a snippet. Cmd+Enter replaces the
card's text, keeping its place, pin and labels; Cmd+Shift+Enter keeps the edited
text as a new card from the same app on the All tab and leaves the original as
it was. Esc cancels. As in the snippet form, edited text pastes plain, and
replacing with a text another card holds is refused. On a snippet, `e` opens the
snippet form.

### Menu

The menu bar icon and the panel's … button, or `m`, open the same menu:

- **Pause recording** stops keeping what is copied until it is turned off.
- **Show site icons** is off until turned on; then a card holding a web address
  shows that site's icon, fetched from the site, the only thing wklejam sends
  over the network.
- **Show menu bar icon** hides the icon when turned off. The menu stays in the
  panel, and opening wklejam again, from Finder or Spotlight, shows the panel.
- **Start at login** opens wklejam when you log in. It is off until turned on;
  if macOS does not allow it, Login Items in System Settings opens.
- **Allow pasting…** offers the Accessibility permission pasting needs.
- **About wklejam** shows the version and a link to the project.
- **Quit** stops wklejam, and nothing is recorded until it is opened again.

## Documentation

| Doc                                          | What it covers                   |
| -------------------------------------------- | -------------------------------- |
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | Design, components, key flows    |
| [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md)   | Dev setup, make targets, testing |
| [docs/RELEASING.md](docs/RELEASING.md)       | How a release is cut             |
| [docs/runbooks/](docs/runbooks/)             | Symptoms, causes and fixes       |

## Changelog

See [CHANGELOG.md](CHANGELOG.md).

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

MIT, see [LICENSE](LICENSE).
