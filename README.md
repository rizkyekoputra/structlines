# structlines

A small Go tool that keeps **one field per line** in keyed struct literals, and fixes the ones that break the rule.

`gofmt` leaves `T{A: 1, B: 2}` as written, and length-based formatters such as `golines` only split lines over a limit, so a short literal with two fields passes both. `structlines` checks the rule itself, whatever the line length.

```go
// before
srv := &http.Server{Addr: ":8080", Handler: mux, ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second,
	IdleTimeout: time.Minute}

// after `structlines -fix`
srv := &http.Server{
	Addr:         ":8080",
	Handler:      mux,
	ReadTimeout:  5 * time.Second,
	WriteTimeout: 10 * time.Second,
	IdleTimeout:  time.Minute,
}
```

A short literal is flagged too, which a line-length tool such as `golines` would leave alone:

```go
// before
var policy = retry{Attempts: 3, Delay: time.Second}

// after
var policy = retry{
	Attempts: 3,
	Delay:    time.Second,
}
```

## Install

```sh
go install github.com/rizkyekoputra/structlines/cmd/structlines@latest
```

## Use

```sh
structlines                      # check every .go file under the current directory
structlines ./internal ./cmd     # check these directories or files
structlines -fix                 # rewrite the files (the result is gofmt-formatted)
structlines -base origin/main    # check only the lines changed since origin/main
```

The command exits with 1 and prints `file:line: put each struct field on its own line (structlines)` for each literal it flags, and with 2 when it cannot run.

**Adopt it on an existing code base** with `-base`. It looks only at literals that touch a changed line, so old code is not reformatted and a merge request check stays small:

```yaml
# GitLab CI / GitHub Actions step: fetch the base commit, then run
- git fetch --depth=200 origin main
- structlines -base origin/main
```

## What it flags

A literal is flagged when two fields share a line, or a field shares the line of `{` or `}`.

Left alone:

- literals with one field, or with positional values (`T{1, 2}`);
- map and slice literals (`map[string]int{ka: 1, kb: 2}`);
- files with a `// Code generated ... DO NOT EDIT.` header;
- `vendor`, `testdata` and dot-directories.

A literal counts as a struct literal when every element is written `Name: value`. An untyped literal nested in a map, such as `{keyA: 1, keyB: 2}`, can therefore be taken for a struct.

## Use as a `go/analysis` analyzer

`structlines.Analyzer` is a standard [`go/analysis`](https://pkg.go.dev/golang.org/x/tools/go/analysis) analyzer. Each diagnostic carries a suggested fix, so it works with `analysistest`, `multichecker`, `singlechecker` and the tools built on them:

```go
import "github.com/rizkyekoputra/structlines"

multichecker.Main(structlines.Analyzer)
```

Note that suggested fixes insert newlines and the trailing comma only. Run `gofmt` afterwards to align the values (the `structlines` command does it for you).

## Use as a library

```go
lines, err := structlines.Check("x.go", src, nil) // lines of flagged literals; nil checks every line
fixed, err := structlines.Fix("x.go", src, nil)   // rewritten, gofmt-formatted source
```

The third argument is a `structlines.Lines` func that says which line numbers count as changed.

## Use as a golangci-lint plugin

The `plugin` package registers `structlines` as a [module plugin](https://golangci-lint.run/docs/plugins/module-plugins/):

```yaml
# .custom-gcl.yml
version: v2.13.2
plugins:
  - module: 'github.com/rizkyekoputra/structlines'
    import: 'github.com/rizkyekoputra/structlines/plugin'
    version: v0.1.0
```

```yaml
# .golangci.yml
version: "2"
linters:
  default: none
  enable:
    - structlines
  settings:
    custom:
      structlines:
        type: module
        description: Keep one field per line in keyed struct literals.
```

Then run `golangci-lint custom` and use the resulting `./custom-gcl` binary. golangci-lint's `--new-from-rev` limits the check to changed code, as `-base` does for the command.

## AI usage

This tool was written with the help of an AI assistant (Claude Code). The author reviewed the code and the tests and is responsible for them.

## License

MIT, see [LICENSE](LICENSE).
