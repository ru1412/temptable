# temptable

Print a Celsius to Fahrenheit table from the terminal. The command takes three integer flags and keeps the output narrow enough to read in a log window.

## Quick start

```sh
git clone https://github.com/ru1412/temptable
cd temptable
go run . --from 0 --to 100 --step 10
```

Sample output:

```text
Celsius	Fahrenheit
0	32.0
10	50.0
20	68.0
30	86.0
40	104.0
50	122.0
60	140.0
70	158.0
80	176.0
90	194.0
100	212.0
```

## Flags

| Flag | Default | Meaning |
| --- | ---: | --- |
| `--from` | `0` | First Celsius value in the main table |
| `--to` | `100` | Last Celsius value in the main table |
| `--step` | `10` | Celsius increment; must be greater than zero |
| `--input` | empty | File with extra ranges, or `-` for stdin |
| `--no-header` | `false` | Omit the `Celsius` and `Fahrenheit` header |

The command exits with status `2` for bad flags or invalid ranges, and status `1` when an input file cannot be read or contains a bad line.

## Extra ranges from stdin

The `--input` flag uses a line scanner, so you can feed it from a pipe. Each non-empty line contains `from to step`. Lines starting with `#` are ignored.

```sh
printf '0 20 10\n100 120 5\n' | go run . --from 0 --to 0 --step 1 --input -
```

The main table prints first. Each scanned range prints after a blank line, using the same formatting as the main table.

## How the code is arranged

- `main.go` parses flags, writes the table, and scans extra ranges.
- `table.go` validates the range and builds the row values.
- `table_test.go` covers conversion, negative starts, and bad ranges.
- `main_test.go` covers CLI output and stdin input.

The conversion is the usual `C * 9/5 + 32`, kept in one small function so the tests can check the table values directly.

## Development and tests

```sh
gofmt -w .
go vet ./...
go test ./...
```

The module has no external dependencies. `go.mod` keeps an empty `require` block so the stdlib-only constraint is easy to see.

## Limits

The tool is meant for small terminal tables. It rejects ranges that would produce more than 10,000 rows, and it expects integer Celsius values. It does not read CSV files, write files, or store history; the log-archive idea is just a useful place to keep reusable range snippets.
