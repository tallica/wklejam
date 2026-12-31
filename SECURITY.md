# Security

<!-- prettier-ignore -->
> [!WARNING]
> **AI-assisted project**<br>
> This codebase was built with [Claude Code](https://claude.com/claude-code). It
> works for the author's specific setup but has not been independently audited.
> Review the code before running it in any security-sensitive or production
> environment.

## Exposure

wklejam reads everything copied in any app and keeps it in
`~/Library/Application Support/wklejam/`, encrypted:

- the SQLite database `wklejam.db`, with its search index and journals, is
  encrypted as a whole (Adiantum, through `ncruces/go-sqlite3`); freed pages are
  zeroed and deleted words are removed from the index, so deleted text does not
  linger in the file;
- each image in `images/` is sealed with AES-256-GCM;
- the hash that spots a repeated copy is keyed, so a guessed text cannot be
  checked against a copy of the folder.

The key is a random 32-byte generic password in the login Keychain (service
`pl.tallica.wklejam`, account `database`, named `Wklejam` in Keychain Access),
never stored in the folder. A copy of the folder on a backup disk or a sync
service is unreadable without it. wklejam is ad-hoc signed, so macOS cannot tell
a new build from another app: after each update it asks once whether wklejam may
use the key (to verify). Deny makes wklejam quit without changing any file.

Encryption does not protect the history from code running as the same user,
which can ask the Keychain for the key as wklejam does, nor on an unlocked,
running Mac; FileVault is what covers a Mac that is off.

A history the key does not open is set aside, not deleted, and a new one starts
([runbooks/history-set-aside.md](docs/runbooks/history-set-aside.md)): one whose
key is lost, or one kept unencrypted by a build before encryption. An
unencrypted history set aside stays readable on disk until its files are
deleted, and deleting only unlinks them: APFS has no secure erase, and Time
Machine snapshots and backups keep their copies.

Items that password managers mark as concealed or transient are not recorded
(the [capture policy](docs/ARCHITECTURE.md#capture)). An app that copies a
secret without those marks is recorded like any other; use "Pause recording" in
the [menu](README.md#menu) before copying one.

wklejam sends nothing over the network unless Show site icons is turned on in
the menu; it is off by default. With it on, a link card in or near view in the
panel, which gets its cards ready before it is opened, fetches
`https://<host>/favicon.ico` for its site, so that site, and the DNS resolver on
the way, learns that a link to it is in the history. The request carries no
cookies, path or query, goes only to public addresses (checked after DNS, so a
name cannot point it at the local network or the Mac itself), skips any system
proxy, and is made once per site while the app runs; a site that could not be
reached, or was failing, is asked again later, at most once a minute.

Pasting needs Accessibility permission, which lets an app post key events to any
app. wklejam uses it only to post Cmd+V after a card is chosen; without the
grant it copies instead.

## Reporting a vulnerability

Report it privately through
[GitHub's private vulnerability reporting](https://github.com/tallica/wklejam/security/advisories/new),
not in a public issue. Include what you found, how to reproduce it, and the
version you ran. Expect an answer within a week; there is no bounty.

## Supported versions

Only the latest release gets fixes while the project is pre-1.0.
