# todoscan

A small CLI that scans a directory tree for `TODO`, `FIXME`, `HACK`, and
similar marker comments, and prints a grouped report.

## Install

```sh
go install github.com/CamGold77/todoscan@latest
```

Or build from source:

```sh
go build -o todoscan .
```

## Usage

```sh
todoscan [flags]
```

Flags:

| Flag    | Default               | Description                                      |
| ------- | --------------------- | ------------------------------------------------- |
| `-path` | `.`                   | Directory to scan                                  |
| `-tags` | `TODO,FIXME,HACK,XXX` | Comma-separated tags to search for                 |
| `-skip` | (none)                | Comma-separated extra directory names to skip      |
| `-fail` | `false`               | Exit with status 1 if any matches are found (useful in CI) |

Directories named `.git`, `node_modules`, `vendor`, `.venv`, `venv`, `dist`,
`build`, and `target` are skipped by default. Binary files are skipped
automatically.

### Examples

```sh
# Scan the current directory
todoscan

# Scan a specific path for only TODO and FIXME
todoscan -path ./src -tags TODO,FIXME

# Fail CI if any markers remain
todoscan -fail
```

## Example output

```
FIXME (1)
  b.go:2: broken

TODO (1)
  a.go:2: refactor this

2 total
```

## License

MIT — see [LICENSE](LICENSE).
