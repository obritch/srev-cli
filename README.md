# srev-cli

`srev` reverses text from the command line. It can flip a whole string rune by
rune, or keep the words intact and reverse their order instead.

## Quick start

```sh
git clone https://github.com/obritch/srev-cli.git
cd srev-cli
go build -o srev .
./srev alpha-beta
```

```
ateb-ahpla
```

## Flags

| Flag | Type | Default | Description |
| --- | --- | --- | --- |
| `--mode` | string | `runes` | `runes` reverses every character, `words` reverses word order |
| `--quiet` | bool | `false` | Write the result without a trailing newline |
| `-h`, `--help` | bool | off | Print the usage text and exit |

Text after the flags is joined with single spaces and reversed. With no text
arguments, `srev` reads from stdin until EOF.

## Modes

- `runes` (default): `srev alpha-beta` prints `ateb-ahpla`.
- `words`: `srev --mode words "alpha beta gamma"` prints `gamma beta alpha`.

Whitespace between words collapses to a single space in `words` mode, so
`"one   two"` comes back as `two one`.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Text was reversed and written |
| `1` | stdin could not be read |
| `2` | Unknown flag, unknown mode, or bad usage |

## Tests

```sh
go test ./...
go vet ./...
```

The tests cover multi-byte runes, empty input, word order, stdin piping, and
the usage errors above.
