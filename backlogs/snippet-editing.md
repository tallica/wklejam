Status: **idea, not started** (2026-12-02).

# Edit a snippet's text

Source: maintainer request, 2026-12-02.

## Why

A snippet's title and language can be changed with `s`, but its text cannot: a
typo or an outdated command means copying a fixed version and saving it again.

## What

1. The snippet form gains a text area for the text, under Title and Language.
   `s` on a snippet opens it filled in; on a plain text card it saves the card
   as a snippet, as now. Enter in the text area is a new line, Cmd+Enter saves,
   Esc cancels, Tab moves between fields.
2. `SaveSnippet` (`internal/store/items.go`) also takes the text. A changed text
   gets a new `hash`, so a later copy of the old text is a new card and a copy
   of the new text moves the snippet up. The FTS update trigger already
   reindexes `text`.
3. A text that matches another live card's hash is refused with "A card with
   this text already exists", since `hash` is `UNIQUE`.
4. An edit drops the item's `rtf` and `html`: they no longer match the text, so
   the snippet pastes plain.
5. Only snippets are edited; history cards keep the text that was copied.

Not this way: opening the text in an outside editor through a temporary file
would write it unencrypted outside the database
([SECURITY.md](../SECURITY.md#exposure)).

## Needs from the maintainer

- Syntax highlighting while typing, or plain text with highlighting on the card
  only (suggested: plain).
- A text matching another card: refuse or merge (suggested: refuse).
- A text area in the 280 pt panel, or a larger separate window (suggested: the
  panel).

## Depends on

Nothing.
