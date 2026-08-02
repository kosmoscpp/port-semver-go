# Decision Log

Keep entries short. Write these AS you hit them, not at the end — you will
forget the interesting ones by hour 40.

## Format
- **What**: the choice
- **Why**: the reasoning
- **Risk**: what could bite us / what we're unsure about

---

## [TODO] Bump semantics with existing prerelease
- **What**: does `bump_patch("1.2.3-alpha")` return `1.2.4` or `1.2.3`
  (finalize without incrementing)?
- **Why**: TODO — check python-semver source / run through fuzz harness
- **Risk**: this is a real divergence point between semver libraries in
  different ecosystems; document whichever way python-semver actually
  behaves and match it exactly.

## [TODO] Scope cuts
- **What**: functions from python-semver intentionally not ported
- **Why**: time budget
- **Risk**: judges may probe for these; be ready to explain the cut in the demo

## [TODO] Regex vs hand-written parser
- **What**: used Go's RE2 regex engine (from semver.org's official pattern)
  instead of a hand-rolled parser
- **Why**: faster to get correct, spec pattern is already battle-tested
- **Risk**: RE2 has no backtracking, so it can't express some patterns —
  wasn't an issue here since the semver grammar is regular, but worth
  a one-line note for reviewers who ask "why not a real parser"

## Scope decided (Aug 1, late night)
**Porting**: parse, major/minor/patch/prerelease/build, compare, bump_major/minor/patch, finalize_version, is_valid, String()
**Cutting**: __hash__, __getitem__, to_dict, to_tuple, replace() — Python-specific ergonomics, don't map to idiomatic Go
**Stretch (decide tomorrow with fresh eyes + a compiler)**: bump_prerelease, bump_build, next_version, match() range syntax — match() is the big one, has its own mini-grammar (>=, <, ~, ^ etc like node-semver ranges)

## First fuzz run: 5/200 mismatches — harness bug, not port bug
- What: initial run flagged 5 mismatches, all on parse_fields where patch=0
- Why: Go's omitempty JSON tag was dropping legitimate zero values (major/minor/patch=0) from the bridge's JSON output; Python side then read the missing field as None and false-flagged a mismatch
- Risk avoided: worth remembering omitempty silently eats real 0/false/"" values — dangerous default for any field where zero is a valid value, not "absent"
- Fix: removed omitempty from Major/Minor/Patch/Compare fields in main.go's response struct
- Result: 0/200 mismatches after fix
