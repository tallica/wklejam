# Architecture

How wklejam is put together and the invariants the code relies on but can't show
by itself. Setup and commands are in [DEVELOPMENT.md](DEVELOPMENT.md).

## Principles

<!-- The few rules that decide most design questions. -->

## Components

| Package          | Job                                                                                                    | Depends on                     |
| ---------------- | ------------------------------------------------------------------------------------------------------ | ------------------------------ |
| `internal/store` | Items, labels and settings in SQLite; FTS5 search over text and titles; pruning and purging of deletes | `modernc.org/sqlite` (pure Go) |

## Key flows

<!-- The two or three paths that matter most, step by step. -->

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
  content and no hash; `Purge` removes tombstones past a given age for good.
  Times are Unix milliseconds.
- **Pruning spares what the user kept.** Only unpinned, unlabelled items count
  against `history.limit`; pinned items (snippets among them) and labelled ones
  are never pruned.
- **The search index follows `items.seq`.** `items_fts` is an FTS5
  external-content table keyed on the integer `seq`, not the implicit rowid,
  which `VACUUM` may renumber; triggers keep it current.
