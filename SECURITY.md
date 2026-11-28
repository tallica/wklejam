# Security

<!-- prettier-ignore -->
> [!WARNING]
> **AI-assisted project**<br>
> This codebase was built with [Claude Code](https://claude.com/claude-code). It
> works for the author's specific setup but has not been independently audited.
> Review the code before running it in any security-sensitive or production
> environment.

## Exposure

wklejam reads everything copied in any app and keeps it, unencrypted, in
`~/Library/Application Support/wklejam/`: text in the SQLite database
`wklejam.db`, images as PNG files in `images/`. Anyone who can read that folder
can read the history; deleted items keep no content.

Items that password managers mark as concealed or transient are not recorded
(the [capture policy](docs/ARCHITECTURE.md#capture)). An app that copies a
secret without those marks is recorded like any other; use "Pause recording" in
the menu bar item before copying one.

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
