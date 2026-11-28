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

wklejam runs in the background with no Dock icon; its menu bar item has Pause
recording and Quit.

## Usage

<!-- The canonical reference for commands, keys or endpoints. -->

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
