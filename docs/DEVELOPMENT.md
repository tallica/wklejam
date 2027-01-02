# Development

Setting up, building and testing wklejam. Design is in
[ARCHITECTURE.md](ARCHITECTURE.md); working rules are in
[AGENTS.md](../AGENTS.md).

## Prerequisites

The app is macOS-only, so development is too:

- macOS 13 or later, with the Xcode Command Line Tools
  (`xcode-select --install`) for the cgo compile of AppKit and WebKit.
- Go at the version in `go.mod`, and golangci-lint.
- Node.js 22.12 or later 22.x, 24.x, or 26 and later (the range vitest supports;
  CI uses 26), with npm, for the frontend and for `npx`, which runs Prettier.
- `git` and `make`.

The Wails CLI needs no install: it is a `tool` in `go.mod`, so the make targets
run it as `go tool wails3`, at the same version as the Wails module.

## Layout

```
.
├── build/       Wails dev config, the app bundle's Info.plist and icon sources
├── cmd/wklejam/ main package: wires the Wails app together
├── docs/        topic docs, runbooks, templates
├── frontend/    Svelte + TypeScript panel, built by Vite and embedded
├── internal/    the app's packages
└── scripts/     helper scripts
```

`frontend/dist/`, `frontend/node_modules/` and `frontend/bindings/` are written
by `make frontend` and not committed. Go's `//go:embed` needs `frontend/dist/`
to exist, so every make target that compiles the module builds the frontend
first.

## Make targets

| Target                          | What it does                                                                       |
| ------------------------------- | ---------------------------------------------------------------------------------- |
| `make check`                    | With `make fmt-check`, the gate before every commit                                |
| `make check-web`                | CI's Linux job, with `fmt-check`: frontend build, svelte-check and vitest          |
| `make check-app`                | CI's macOS job: `vet`, golangci-lint, `race`, `build`, `notices-check` and `audit` |
| `make lint`                     | golangci-lint, and svelte-check for the frontend's types                           |
| `make test`                     | Go tests, then the frontend's vitest tests                                         |
| `make fmt`                      | Format the tree; Prettier wraps Markdown at 80 columns                             |
| `make fmt-check`                | Fails if Prettier would change anything; CI runs it                                |
| `make release-notes TAG=vX.Y.Z` | Print a version's CHANGELOG section                                                |
| `make icons`                    | Render `build/icons/*.svg` into the committed icon files                           |

## Testing

`make test` runs the Go tests and the frontend's vitest tests
(`frontend/src/lib/*.test.ts`). The store is tested on a temporary database, and
the capture policy, the panel's services (pasting among them) and its key
handling with fakes; the pasteboard, the panel window, the global shortcut and
the Accessibility grant and Cmd+V that pasting needs require a logged-in Mac
session and are checked by hand.

Before a release, with `make run`:

1. Copy text in TextEdit and an image in Preview. Press Cmd+Shift+V in TextEdit:
   the panel opens along the bottom of the screen, above the Dock, with both as
   cards, newest first, and TextEdit stays the active app (its name stays in the
   menu bar).
2. Left and Right move the selection and stop at the first and last card;
   Cmd+Shift+V again hides the panel.
3. With pasting allowed in System Settings > Privacy & Security > Accessibility
   (for `make run`, the terminal's grant counts, as
   [runbooks/paste-does-nothing.md](runbooks/paste-does-nothing.md) says), Enter
   on a card hides the panel and pastes it into TextEdit; the card is first the
   next time, with no second copy of it. Cmd+2 pastes the second card.
   Shift+Enter hides the panel and pastes nothing, and Cmd+V then pastes the
   card.
4. `p` pins a card (a dot on it); Delete removes it.
5. With the panel open, click another app's window: the panel hides.
6. With two displays, move the pointer to the other one and press Cmd+Shift+V:
   the panel opens on that display.
7. In a browser, Cmd+Shift+V opens the panel rather than pasting without
   formatting.
8. Remove the grant from the Accessibility list and press Cmd+Shift+V: the panel
   says Enter copies only, and Enter copies without pasting. Allow pasting… in
   the menu offers the grant; once it is on, the next Cmd+Shift+V shows no hint
   and Enter pastes.
9. Press `/` and type the start of a word from a card: only matching cards
   remain, with the match marked, and the field takes the keys (`p` types a
   letter). Left and Right still move, Enter pastes the selected result, even
   when pressed as soon as the word is typed, Down leaves the field so `p` pins
   the result, and Esc clears and leaves the field, even when it is empty,
   before the next Esc selects the first card and the one after hides the panel.
   A copy made while the panel is open does not move the selection off its card.
   The search is empty and unfocused the next time the panel opens, the first
   time after launch included. Select the third card, hide the panel with
   Cmd+Shift+V and open it again: the third card is still selected and in view.
   Press Esc, hide the panel, copy something and open it again: the new copy is
   first and selected. Open, hide, copy and open again without moving the
   selection: the new copy is selected.
10. Press `l` on a card, type a name and press Enter: the label is added to the
    card and shows as a dot on it and as a tab. Try each label key in
    [README.md](../README.md#usage); the panel opens with the picker closed.
11. Copy some code, press `s` on its card, give it a title, pick its language
    and press Enter: the card shows the title, is pinned and is highlighted, in
    both the light and the dark appearance. It is on the Snippets tab; `p` takes
    it off. An empty title is refused. Press `s` again: the panel grows taller,
    its bottom edge still above the Dock. Edit the text and press Cmd+Enter: the
    panel is back to its usual height, the card shows the new text, and a search
    finds its new words. Press `s` and Esc, then Cmd+Shift+V twice: the panel
    opens at its usual height.
12. Press `n` on an empty Snippets tab, type a title and some text, and press
    Cmd+Enter: the panel shows the Snippets tab with the new snippet selected,
    and Enter pastes it. With a search typed, the + button after the tabs opens
    the same form, and saving clears the search. Copy a text in TextEdit, then
    press `n` and save that same text: its card becomes the snippet rather than
    a second card appearing. Saving the text of a snippet again is refused.
13. Copy `git pull` with formatting, press `e` on its card, change it to
    `git pull --rebase` and press Cmd+Enter: the card keeps its place, shows the
    new text, and "Formatted" leaves it. Press `e`, edit again and press
    Cmd+Shift+Enter: a new card from the same app is first on the All tab and
    the edited card is unchanged. Replacing with the text of another card is
    refused. `e` on a snippet opens the snippet form.
14. Click a card: it is selected, and TextEdit stays the active app.
    Double-click it: it pastes, and Shift+double-click copies without pasting. A
    mouse wheel scrolls the strip sideways, a trackpad swipe still does, and
    clicking a tab shows it without taking Enter away from the cards.
15. Back up `~/Library/Application Support/wklejam/` first. Launched over a
    history from a build before encryption, wklejam sets it aside byte for byte,
    as [runbooks/history-set-aside.md](runbooks/history-set-aside.md) describes,
    and starts an empty one: once something is copied,
    `strings wklejam.db | grep <a copied word>` finds nothing and `images/`
    holds only `.bin` files.
16. After `make build`, the first launch asks once for Keychain access; Always
    Allow, and the next launch of the same build does not ask. Deny instead:
    wklejam quits and the data folder is unchanged.
17. Delete the `Wklejam` item in Keychain Access and launch: the history is set
    aside as [runbooks/history-set-aside.md](runbooks/history-set-aside.md)
    describes, the panel shows its notice the first time it opens and not after,
    and new copies are recorded.
18. Choose About wklejam in the menu: the About panel opens in front of the
    current app with the icon, the version and commit, the copyright and a link
    that opens the project page. Cmd+Shift+V still opens the history panel while
    it is up, and closing it leaves wklejam running.
19. Click the panel's … button, then press `m`: each opens the menu above the
    panel, without Show panel, and the panel stays open; the arrow keys and
    Enter work in it. Turn off Show menu bar icon: the icon goes, and stays gone
    after a restart. `open ~/Applications/Wklejam.app` shows the panel. Turn the
    option on again: the icon is back, and its menu shows the same checkmarks.
20. With the app from `make install`, turn on Start at login: Wklejam is listed
    under Login Items in System Settings, and after logging out and in it runs
    without showing the panel. Turn the option off: it is no longer listed. Turn
    it on, turn it off in System Settings and restart wklejam: the option is
    off, and choosing it either turns it on or opens Login Items.
21. Copy a web address and turn on Show site icons: the card gets its site's
    icon without a restart. Quit, turn the network off, launch, turn it on again
    and wait a minute: the icon is there once the panel has been opened.
22. With a history of many images, open the panel: the cards in view have their
    pictures at once. Scroll with the wheel and with Right to the far end:
    pictures are there as cards come into view, or follow within a moment.
23. With `make run` and throwaway copies, right-click a formatted text card, a
    link, an image, a files card and a snippet: each is selected and its menu,
    whole on screen also at the right-hand end of the strip, has only the items
    that apply, with their keys (↩ and ⌫ included). Choose every item once: it
    does what its key does, and Labels… opens the picker ready for the keyboard.
    Move to Delete with the arrows and press Enter: Delete runs, not Paste. A
    letter pressed while the menu is open runs its item or does nothing. Esc and
    a click elsewhere in the panel close the menu only; a click in another app
    hides both. Control-click a card's pin: the menu opens and the card stays
    pinned. Right-click with the search field focused: the keys then act on the
    card. Delete a search result, and a card partly off the strip's edge: that
    card goes. With the menu open, `pbcopy` something from a terminal after a
    `sleep`, then choose Delete: the right-clicked card goes, not its neighbour.
24. With `make run` and throwaway labels, right-click and Control-click a
    label's tab: the menu has Rename…, Colour, New label… and Delete…, and the
    tab on show stays. On All, Pinned, Snippets, + and the empty space of the
    row, above and below the tabs too, it has New label… alone. Choose Rename…
    with a held Return: the field opens with the name selected and stays. Enter
    saves, Esc cancels with the panel still open, an empty name does nothing and
    a taken one is refused beside the field. An input method's confirm and
    cancel keys do not save or close. With a changed name, click a card, another
    tab, + and empty space: each saves it and does what it always does, and a
    right-click on another tab opens its menu. Hide the panel mid-name: the name
    is unchanged and the field gone. `pbcopy` from a terminal while naming: the
    field and its text stay. With more labels than fit the row, rename the first
    and the last: the field, its ring and the reason for a refusal stay in view.
    Choose Delete… with a held Return: the sheet stays until Enter is pressed
    anew, Tab does nothing and Esc closes it. Deleting the label on show goes to
    All, and its cards stay. Choose New label…, with no labels too: an empty
    field follows the last label, after a separator. Enter makes the label on no
    card and the tab on show stays; with nothing typed, Enter does nothing and a
    click elsewhere drops it. Type a name that sorts first and hold the mouse
    down on another tab for a second before releasing: that tab is shown and the
    label is made. Right-click inside the field: the system menu opens. Under
    Colour are eight round swatches, sharp on a Retina display and the same
    colour as the dots, with the label's own checked. Choose another: the dots
    on the tab and its cards change at once, and the next menu checks it.

## Go targets

`make fmt` runs golangci-lint's formatters before Prettier, and `make lint` is
what checks Go formatting.

| Target               | What it does                                    |
| -------------------- | ----------------------------------------------- |
| `make frontend`      | Install npm packages and build `frontend/dist/` |
| `make bindings`      | Generate the frontend's Go bindings             |
| `make build`         | Ad-hoc signed `bin/Wklejam.app`                 |
| `make run`           | Build, then run the app with logs in the shell  |
| `make dev`           | Rebuild on Go changes; Vite hot-reloads the UI  |
| `make dev-binary`    | The unbundled binary `make dev` runs            |
| `make install`       | Copy the app bundle to `~/Applications`         |
| `make race`          | Tests with the race detector                    |
| `make vet`           | `go vet` over every package                     |
| `make audit`         | govulncheck: vulnerabilities the code can reach |
| `make notices`       | THIRD_PARTY_NOTICES.md from what the app ships  |
| `make notices-check` | Fails if THIRD_PARTY_NOTICES.md is stale        |
| `make package`       | The release zip and its checksum, in `dist/`    |
| `make clean`         | Remove build output and generated bindings      |
