# wcgo-tally

A small Go CLI that counts unique words in a text file and prints the most frequent words. It is built for learning: one package, standard library only, and a test file that exercises the scanner and argument parsing.

## Quick start

Install from source:

```sh
go install github.com/4mekid/wcgo-tally@latest
```

## Usage

```text
wcgo FILE [--top N]
```

`FILE` is required. `--top` defaults to `10` and must be a positive integer.

### Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--top N` | `10` | Number of rows to print |
| `-h`, `--help` | | Print usage and exit |

### Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Success |
| `1` | File or scanner error |
| `2` | Invalid arguments |

## Example

Given `sample.txt`:

```text
the quick brown fox jumps over the lazy dog
the dog barks
```

Run:

```sh
wcgo sample.txt --top 3
```

Output:

```text
the                  3
dog                  2
barks                1
```

Words are lowercased and trimmed of surrounding punctuation. Ties are ordered alphabetically.

## How it works

`scanWords` reads with `bufio.Scanner` using `ScanWords`, normalizes each token, and stores counts in a map. `TopWords` copies the map into a slice, sorts by count descending and word ascending, then applies the limit.

## Tests

```sh
go test ./...
```

The tests cover case folding, punctuation trimming, top-word ordering, file-before-flag parsing, and invalid `--top` values.

## License

MIT
