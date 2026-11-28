# wklejam

Clipboard manager

## Status

Early development; expect breaking changes.

## Requirements

macOS 13 Ventura or later.

## Install / run

There are no release downloads yet. To build from source, with the tools in
[docs/DEVELOPMENT.md](docs/DEVELOPMENT.md#prerequisites):

```sh
make install
open ~/Applications/wklejam.app
```

wklejam runs in the background with no Dock icon; its menu bar item has Show
panel, Pause recording and Quit.

## Usage

Press Cmd+Shift+V in any app to open the panel: a strip of cards along the
bottom of the screen under the pointer, newest first, one per item copied. It
hides again when you choose a card, press Esc or click outside it.

| Key                  | Action                                                |
| -------------------- | ----------------------------------------------------- |
| Cmd+Shift+V          | Show the panel; again while it shows hides it         |
| Left / Right         | Previous / next card, wrapping at the ends            |
| Cmd+1 … Cmd+9        | Copy the nth card and hide the panel                  |
| Enter or Shift+Enter | Copy the selected card and hide the panel             |
| `p`                  | Pin or unpin the selected card; pinned cards are kept |
| Delete               | Delete the selected card                              |
| Esc                  | Hide the panel                                        |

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
