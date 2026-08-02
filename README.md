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

## Testing & Equivalence
- 4 unit test suites (go test ./...), all passing
- Differential fuzzing against the real python-semver: ~20,000 generated
  cases across seeds 0, -1, 5, 2 — 0 mismatches on the current build
- Two real issues surfaced during fuzzing and fixed (see DECISIONS.md):
  a JSON serialization bug that dropped legitimate zero values, and a
  zero-padding bug in bump_build/bump_prerelease that didn't preserve
  digit width on increment (e.g. V00 → V1 instead of V01)
- Original test suite hash + source commit recorded above, untouched

## Benchmark
Measured on an Intel Core 2 Duo E7500 @ 2.93GHz (Linux Mint XFCE, 2GB RAM).

| Operation | Go (this port) | Python (original) | Speedup |
|---|---|---|---|
| Parse   | 2,668 ns/op | 8,188 ns/op | ~3.1x |
| Compare | 7.5 ns/op   | 2,725 ns/op | ~363x |

Reprodue:
go test ./semver -bench=. -benchtime=1s
python3 -c "
import timeit, semver
print(timeit.timeit(lambda: semver.Version.parse('1.2.3-alpha.1+build.5'), number=100000)/1000001e9, 'ns/op parse')
v1 = semver.Version.parse('1.2.3-alpha.1'); v2 = semver.Version.parse('1.2.4-beta.2')
print(timeit.timeit(lambda: v1.compare(v2), number=100000)/1000001e9, 'ns/op compare')
"

## Original test suite hash
The original repo's test directory was hashed, untouched, at Sat Aug 1, 23:57:22 IST 2026,
against python-semver commit `fdec4ae1e5e296e890a5da0fb582b54f1af0da34`.

`1c0ae061cd6875c98bb6d5bce06ee174c6491028df8c21012e6a0c185a3875ae`

Reproduce with:
find original/tests -type f | sort | xargs sha256sum | sha256sum
