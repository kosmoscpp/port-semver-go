# port-semver-go

A Go port of [python-semver](https://github.com/python-semver/python-semver)
(commit: `TODO paste hash here`), built for PORT MORTEM 2026.

Track: **Open Pair** (Python → Go).

## What's ported
- `Parse` / `String` — full SemVer 2.0.0 grammar
- `Compare` — precedence rules per semver.org section 11
- `BumpMajor` / `BumpMinor` / `BumpPatch`
- `IsValid`

## What's NOT ported (scope cut, documented)
- TODO: list any python-semver functions you deliberately skip (e.g. `replace`,
  `match` range syntax, the CLI wrapper) and why.

## Build
```
go build -o semverport .
go test ./...
```

## Differential fuzzing
```
pip install semver
go build -o semverport .
cd fuzz && python3 differential_fuzz.py --cases 5000
```

## Original test suite hash
The original repo's test directory was hashed, untouched, at:
`TODO: sha256sum output + timestamp`

## Benchmark
TODO: `go test -bench=.` vs Python `timeit` numbers, table here.
