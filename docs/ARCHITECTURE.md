# Architecture

How wklejam is put together and the invariants the code relies on but can't show
by itself. Setup and commands are in [DEVELOPMENT.md](DEVELOPMENT.md).

## Principles

<!-- The few rules that decide most design questions. -->

## Components

| Package               | Job                                                                                                    | Depends on                     |
| --------------------- | ------------------------------------------------------------------------------------------------------ | ------------------------------ |
| `internal/store`      | Items, labels and settings in SQLite; FTS5 search over text and titles; pruning and purging of deletes | `modernc.org/sqlite` (pure Go) |
| `internal/history`    | The watcher loop and capture policy: what is recorded, pause, own-write suppression                    | `internal/store`               |
| `internal/pasteboard` | The macOS general pasteboard: change count, types, text, PNG, the app in front                         | AppKit (cgo, darwin only)      |

## Key flows

### Capture

macOS posts no event when the clipboard changes, so `history.Watcher` polls the
pasteboard's change count every 250 ms from startup until the app quits. The
count at startup is the baseline: what was copied before launch, perhaps a
secret, is not recorded.

1. An unchanged count ends the poll; nothing is read.
2. While `history.paused` is set, or when it cannot be read, the change is
   passed over and stays unrecorded after recording resumes.
3. The pasteboard's types, text and image are read; TIFF is converted to PNG,
   and an image that does not decode is logged and dropped, so its text can
   still be kept. The app in front at that moment is taken as the one that
   copied.
4. The capture policy decides what is kept:
   - an item carrying `org.nspasteboard.ConcealedType` or
     `org.nspasteboard.TransientType` (the
     [nspasteboard.org](http://nspasteboard.org) convention password managers
     follow) or a file reference (`public.file-url`) is skipped;
   - an image is preferred over text; one over 10 MB falls back to the text;
   - text over 1 MB, and blank text, are skipped.
5. The item is upserted (a repeat moves the existing card to the top), history
   is pruned to `history.limit`, and `history:changed` is sent to the frontend.

The app's own writes to the pasteboard go through `Watcher.OwnWrite`, which
records the change count they leave, so a chosen card is not captured again.

## Invariants

- **One data directory.** The database `wklejam.db` and the `images/` folder of
  PNG files it points at live together in the directory `store.Open` is given,
  meant to be `~/Library/Application Support/wklejam/` for the app. Image
  content is never stored in the database.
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
  which `VACUUM` may renumber; triggers keep it current.
