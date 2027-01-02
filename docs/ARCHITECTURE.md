# Architecture

How wklejam is put together and the invariants the code relies on but can't show
by itself. Setup and commands are in [DEVELOPMENT.md](DEVELOPMENT.md).

## Components

| Package               | Job                                                                                                 | Depends on                                                |
| --------------------- | --------------------------------------------------------------------------------------------------- | --------------------------------------------------------- |
| `internal/store`      | Items, labels and settings in encrypted SQLite; sealed image files; FTS5 search; pruning; set-aside | `ncruces/go-sqlite3` (pure Go, wasm), `internal/keystore` |
| `internal/history`    | The watcher loop and capture policy: what is recorded, pause, own-write suppression                 | `internal/store`                                          |
| `internal/pasteboard` | The macOS general pasteboard: change count, types, text, RTF, HTML, PNG, the app in front           | AppKit (cgo, darwin only)                                 |
| `internal/fileicon`   | The Finder icon of a file or an app, as PNG, for the cards                                          | AppKit (cgo, darwin only)                                 |
| `internal/cursor`     | Where the mouse pointer is, to pick the screen the panel opens on                                   | AppKit (cgo, darwin only)                                 |
| `internal/corners`    | Which corners of a window are rounded, to keep the panel square along the bottom                    | AppKit (cgo, darwin only)                                 |
| `internal/opacity`    | How opaque a window is, to keep the panel unseen until it has painted                               | AppKit (cgo, darwin only)                                 |
| `internal/paste`      | The app in front when the panel opens; bringing it back and posting Cmd+V into it                   | AppKit, Accessibility (cgo, darwin only)                  |
| `internal/keystore`   | The database key in the login Keychain; a refused prompt never reads as a missing key               | Security (cgo, darwin only)                               |
| `internal/ui`         | The panel window and the services its frontend calls; serves image files to the cards               | Wails, `internal/store`                                   |
| `internal/about`      | The standard About panel: version, description and project link                                     | AppKit (cgo, darwin only)                                 |
| `internal/version`    | The version, commit and build date, set at link time                                                |                                                           |

## Key flows

### Startup

Before the app is built, `store.Prepare` checks whether `wklejam.db` holds
anything and reads the key from the Keychain, and decides what to do; it changes
no file. A missing or empty file counts as none, and any other file as existing,
whatever its bytes: one the key does not decrypt, such as a plaintext history
from a build before encryption, is found out when it is opened. With no
database, an `images/` folder that holds anything is set aside too, so the new
history never holds images it did not write.

| Database file | Key in the Keychain | Action                                           |
| ------------- | ------------------- | ------------------------------------------------ |
| none          | found or not found  | store a new key if needed, open a fresh history  |
| none, images  | found or not found  | store a new key if needed, set `images/` aside   |
| existing      | found               | open; if the key does not decrypt it, set aside  |
| existing      | not found           | store a new key, set aside, open a fresh history |
| any           | refused or an error | quit with the error; no file or key is changed   |

A Keychain item that is not 32 bytes is an error too, never replaced. Only
`errSecItemNotFound` reads as a missing key.

`store.Start` then acts on the decision:

1. **Open.** The key is first checked through an immutable connection, which
   writes nothing: a read-write connection that cannot decrypt the `-wal`
   truncates it on close. A key that does not decrypt the file is `ErrWrongKey`.
2. **Set aside.** `wklejam.db` becomes
   `wklejam.db.unreadable-<YYYYMMDD-HHMMSS>`, its `-wal`, `-shm` and `-journal`
   follow under that name with their suffix, and `images/` becomes
   `images.unreadable-<YYYYMMDD-HHMMSS>`, since the new key reads neither. The
   database files are hard-linked under the new names and the folder synced
   before the old names are removed, journals first, so neither a crash nor a
   power loss parts the database from its journal. A fresh history is opened,
   and the panel shows a notice the first time it opens.

### Capture

macOS posts no event when the clipboard changes, so `history.Watcher` polls the
pasteboard's change count every 250 ms from startup until the app quits. The
count at startup is the baseline: what was copied before launch, perhaps a
secret, is not recorded.

1. An unchanged count ends the poll; nothing is read.
2. While `history.paused` is set, or when it cannot be read, the change is
   passed over and stays unrecorded after recording resumes.
3. The pasteboard's types, the paths of the files it references, text, RTF, HTML
   and image are read; RTF, HTML and the image are not read when there are
   files, and the image is not read when the text is formatted text as step 4
   defines it. TIFF is converted to PNG, and an image that does not decode is
   logged and dropped, so its text can still be kept. The app in front at that
   moment is taken as the one that copied, and its name and bundle id are kept
   with the item. The types are read first, and nothing else when they mark the
   item as one step 4 skips. An app clears the pasteboard or declares its types,
   which changes the count, and then writes to it, which does not: a pasteboard
   with no content is read again for up to four polls (whether that is long
   enough for every app is to verify), and one whose count changed during the
   read is read again at the next.
4. The capture policy decides what is kept:
   - an item carrying `org.nspasteboard.ConcealedType` or
     `org.nspasteboard.TransientType` (the
     [nspasteboard.org](http://nspasteboard.org) convention password managers
     follow) is skipped;
   - copied files (`public.file-url`) are kept as a `files` item holding their
     paths, one per line, never their name or icon; one with no path is skipped;
   - non-blank text up to 1 MB with RTF or HTML is a text item that keeps each
     of them up to 2 MB, so a copy from an app that adds a picture of the
     selection, such as Numbers (Excel to verify), is text; one over the cap is
     kept plain;
   - otherwise an image is preferred over text; one over 10 MB falls back to the
     text;
   - text over 1 MB, and blank text, are skipped.
5. The item is upserted (a repeat moves the existing card to the top), history
   is pruned to `history.limit`, and `history:changed` is sent to the frontend.

The app's own writes to the pasteboard go through `Watcher.OwnWrite`, which
records the change count they leave, so a chosen card is not captured again.

### Panel

The panel is a Wails window backed by a non-activating `NSPanel`, so showing it
leaves the app in front active. Cmd+Shift+V is a Carbon global hot key, which
needs no Accessibility permission.

1. **Open.** The app in front is remembered as the one to paste into, unless it
   is wklejam itself. The panel is sized to the full width of the work area of
   the screen under the pointer, 280 pt high along its bottom edge (above the
   Dock), shown and made key. While the snippet or edit form is open,
   `Panel.SetTall` grows it to 480 pt on the same screen, capped at the work
   area's height, and it returns to 280 pt when the form closes. The frontend
   has already set up the view the panel opens on, at the last hide and on each
   copy since (`panel:hidden`, `history:changed`), so the panel shows without a
   jump; `panel:shown` only reloads it again. WebKit paints nothing while the
   window is hidden, so the panel opens fully transparent, still showing its
   last picture, and turns opaque when the frontend reports the new one painted
   (`Panel.Painted`), or after 250 ms. A selection the user moved off the first
   card stays on its card; otherwise, or after a card was chosen, the first card
   is selected, whichever card that now is.
2. **Choose.** `Items.Choose` writes the item to the pasteboard through
   `Watcher.OwnWrite` (a `files` item as file URLs, as Finder's copy does;
   formatted text with the RTF and HTML read from the store for it, unless the
   frontend asks for plain text), bumps the item's `used_at` and hides the
   panel. The bump is needed since the watcher passes over the app's own write
   and so cannot move the card up, and it comes before the hide, on which the
   frontend sets up the next open; its failure is only logged. To paste, it
   brings the remembered app back to the front, waits briefly (`pasteDelay`, to
   verify) for it to take the keyboard, and posts Cmd+V; the panel is hidden
   first so the key event cannot reach it. Posting needs Accessibility
   permission, which `Panel.PasteAllowed` reports for the panel's hint; without
   it, or when the remembered app has quit, the item is only copied. Once the
   item is copied, `Choose` returns an outcome (pasted, copied, or why it only
   copied) rather than an error, and the frontend turns a copy meant to paste
   into a notice that stays until the next choose; an error means nothing was
   copied.
3. **Hide.** When the frontend asks (the keys are in
   [README.md](../README.md#usage)), after a choose, and when the panel loses
   key status, as it does on a click in another app.

Cards carry a text preview of their first lines, not the whole text, with the
whole text's character count and a `formatted` flag for text kept with RTF or
HTML; nothing copied is rendered as HTML, so the panel shows only the plain
text. Image cards carry a `/images/<id>.png` URL, which an asset server
middleware answers with the PNG the store decrypts from `images/<id>.bin`. Files
cards carry their count and the name, shortened folder and
`/file-icons/<id>/<n>.png` URL of their first four files; that middleware draws
the Finder icon of the item's `n`th path, so a URL never names a path, and
answers 404 for a file that is gone. A files card's total size comes from
`Items.FilesSize`, not with the list, since a stat can stall on a slow volume. A
card asks for its image, file icons, site icon and files' size only once it is
in view or within a panel's width of it. Each card's header shows the copying
app's icon, from `/app-icons/<bundle id>.png`, on a band of its colour: the
average of the most common hue among the coloured, opaque pixels of the icon,
drawn by the panel at one lightness for every app so the bands read evenly. Both
are worked out once per bundle id while the app runs; an app with a grey icon
gets no colour, and one no longer installed gets neither. A link card's site
icon comes from `/favicons/<host>`, which fetches the site's `/favicon.ico` once
per host while the app runs and only while the `links.siteIcons` setting is on.
A site that could not be reached, or was failing, is not remembered as having no
icon: the panel asks again for icons that failed each time it opens and when the
setting changes (`siteIcons:changed`). What the fetch may reach, and how often,
is in [SECURITY.md](../SECURITY.md#exposure).

### Menu

The menu bar icon and the panel open one native menu, built in `cmd/wklejam`, so
their checkmarks always agree. The panel leaves Show panel out while its menu is
open. With `menubar.icon` off there is no menu bar item, and the panel's menu
and a second launch are the ways in.

A right-click on a card opens a second native menu, built in `internal/ui`,
cleared and refilled on each open with the items the frontend asks for. A choice
comes back as a `card:chosen` event carrying the card's id, not as the result of
the call that opened the menu: Wails runs the click handler in its own
goroutine, which can run after that call has returned, and the list may change
in between. That Enter runs the highlighted item rather than Paste, whose key it
is, is to verify.

A right-click on the tab row opens a third, filled and answered in the same way,
with `label:chosen` as its event; off a label's tab the id is empty. One lock
covers the card and label menus, so a call while either is open is dropped.

The swatches in its Colour submenu are SVG given to `NSImage`. That they draw
round and sharp in the menu, and that they draw at all on macOS 13, the oldest
version the app allows, is to verify.

Rename… puts a text field in the tab's place, and New label… one after the last
label. A press of the mouse elsewhere closes it, rather than the field losing
focus: tabs keep the focus where it is, and focus is also lost when the panel
hides. That press saves the name only once the click has landed, and the field
keeps its place until then, so that the reload moves no tab from under the
pointer. A clicked tab loads after that reload, since only the latest load
counts. That the field gets the keyboard once the native menu closes, and that a
Return held since the menu arrives as a repeat, which the delete sheet relies on
to ignore it, are to verify.

Start at login is not in the settings table: macOS keeps the login item, which
can also be turned off in System Settings, so its state is read from macOS when
wklejam starts. That the item starts the app at login, and still does after an
update of the ad-hoc signed app, is to verify.

## Invariants

- **One data directory.** The database `wklejam.db` and the `images/` folder of
  sealed image files it points at live together in the directory `store.Open` is
  given, meant to be `~/Library/Application Support/wklejam/` for the app. Image
  content is never stored in the database.
- **Nothing is written in plaintext.** The database and its journals go through
  the encrypting VFS with the key from the Keychain, temporary tables stay in
  memory, and each image file is AES-256-GCM with its file name as associated
  data, so a file moved to another item's name does not decrypt. Images are
  written under a temporary name, synced and renamed. A crash before the item is
  committed leaves a file no item has; the startup purge notes it and removes it
  30 days after it was first found, not at once, in case a newer database is yet
  to be put back.
- **An unreadable history is kept.** It is set aside byte for byte, never
  deleted or overwritten; only the set-aside decision and `ErrWrongKey` lead
  there, never a refused Keychain prompt or an I/O error.
- **Schema versions are migrations.** `internal/store/migrations/NNN_*.sql` run
  in order, each in a transaction that sets `PRAGMA user_version` to its number.
  A file once released is never edited; a change is a new file. The store
  refuses a database whose version is newer than its newest migration.
- **Ids are ready for sync.** Items and labels have UUID ids, an `updated_at`,
  and are deleted by setting `deleted_at`, so a later sync can merge and carry
  deletions. An item's labels are part of the item: changing them bumps its
  `updated_at`, and a label's tombstone takes it off every item, so
  `item_labels` rows need no tombstones of their own. A deleted item keeps no
  content and no hash; the app purges tombstones older than 30 days at startup.
  Times are Unix milliseconds.
- **Pruning spares what the user kept.** Only unpinned, unlabelled items count
  against `history.limit`; pinned items (snippets among them) and labelled ones
  are never pruned.
- **The search index follows `items.seq`.** `items_fts` is an FTS5
  external-content table keyed on the integer `seq`, not the implicit rowid,
  which `VACUUM` may renumber; triggers keep it current. Its `secure-delete`
  option is on, since `PRAGMA secure_delete` does not reach words FTS5 keeps
  until its segments merge.
