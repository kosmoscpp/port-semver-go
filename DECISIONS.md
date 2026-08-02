#Decision Log

Notes on the calls I made while porting python-semver to Go, written as I
went (mostly).

------------------------------------------------------------------------------

##Why this repo
I started working on it when i had like 2 days only, so I wanted something small enough to
actually finish and prove correct, not something ambitious that I'd run
out of time debugging. Semver parsing is about as contained as it gets 
no I/O, no state, just numbers and string rules. The hackathon's own
exampleson discord pointed at node-semver as a good target for this exact reason,
so I went with python-semver, the Python sibling of that as i am most fimilar with python, and have
 worked with mostly python in almost all my projects. 

## Scope: what I ported vs skipped
Read through original/src/semver/version.py to decide this before
writing more code (didnt wanted to waste more time.. as it was already night, it can be seen by the time
github repo was created..)

Ported: parse, major/minor/patch/prerelease/build fields, compare,
bump_major/minor/patch, bump_prerelease/bump_build, finalize_version,
is_valid, String().

Skipped: __hash__, __getitem__, to_dict, to_tuple, replace().
These are Python-ergonomics stuff (dict-style access, hashing for use in
sets, tuple conversion) that don't really map to idiomatic Go — Go doesn't need 
a hash__hash__ equivalent for a struct like this, and Compare()
already coveltt __lt__/__eq__/etc are doing under the hood.

Cut deliberately, not out of laziness: match() — range syntax like
>=1.0.0 <2.0.0. This is its own mini-grammar, meaningfully bigger scope
than everything else combined, and I'd rather ship a small port that's
fully proven than a bigger one with an unfuzzed corner. Also same for next_version() ,
but i may add it later, if time allows.

## bump_patch on a version with an existing prerelease
Wasn't sure if bumping patch on something like 1.2.3-alpha should give
1.2.4 or just strip the alpha and stay at 1.2.3. Turned out
python-semver has a separate finalize_version() method for the "just
drop it" case, so bump_patch always increments regardless of whether a
prerelease exists. Makes sense in hindsight, I was overthinking this one
before actually reading their source.

## bump_prerelease / bump_build default token
Their docstring examples were actually inconsistent with each other like
bump_prerelease() with no args showed 'rc.2' in one example line but
bump_prerelease(None) showed 'rc.1' right below it, even though the
signature says the default already is 'rc'. Ran it myself instead of
trusting the docs:
default: rc.1
empty:   1
none:    rc.1
custom:  beta.1
So None and omitted both act like 'rc', and an empty string means "no
prefix, just a bare number." Matched that in Go rather than the
docstring.

##The omitempty bug (first real fuzz run)
First 5000-case differential fuzz run threw 5 mismatches, all involving a
version with patch=0. Turned out to be Go's omitempty JSON tag quietly
dropping any field equal to its zero value , so the CLI bridge was
sending no "patch" field at all instead of "patch": 0, and the Python
side read the missing key as None, which obviously didn't match 0.
Not a bug in the actual port logic btw, just in the test harness I built to
talk to it. Fixed by removing omitempty from the numeric fields. Good
lesson learned.. omitempty is dangerous on any field where zero is a legitimate
value rather than absent.

##A Real bug: zero-padding lost on increment
This one the fuzzer actually caught something for real. bump_build("8.35.21+V00")
gave "V1" in my Go port but "V01" in python-semver — the original
preserves the zero-padded width when incrementing a numeric identifier,
mine just parsed it to a plain int and reformatted without padding.
Fixed by padding the result back to the original digit width by adding digits and width in 
incrementLastNumber func in semver.go, instead of using a plain 
integer-to-string conversion. Verified 0/5000 after the
fix, then reran across seeds 0, -1, 5, 2 (~20,000 cases total), so that to be sure
it wasn't just a one-off.

##Regex vs hand-written parser
Used Go's built-in regexp package with the official pattern straight from
semver.org, instead of writing a parser by hand. Faster to get right
since that pattern is already battle-tested by a lot of other
implementations. Go's regex engine (RE2) can't backtrack, which rules out
some pattern styles, but semver's grammar doesn't need backtracking so it
wasn't a real constraint here.

##How about adding next_version?
It's really just bump + a token, could add, as i still have time.

## Caught: hashed commit didn't match the pip version being fuzzed against
While implementing next_version(), noticed my hand-traced expected output
didn't match what the installed pip package (semver 3.0.4) actually
returned. Diffed the function source directly and found the commit I'd
hashed on day one was from main, which is ahead of the last published
release — main had an unreleased rewrite of next_version() (added a
bump_when_empty param, changed the "already has this prerelease" logic).
Repinned original/ to the 3.0.4 tag to match pip exactly, recomputed the
test-suite hash against that pinned commit. Everything fuzzed before this
point (parse/compare/bump_major/minor/patch, the omitempty fix, the
zero-padding fix) should still hold since none of that logic changed
between main and 3.0.4 — but worth flagging this as the reason the
provenance commit hash changed partway through.

## Added next_version() after all
Cut it initially, then realized it's pure composition of bump_major/
minor/patch/prerelease which were already ported and proven — low risk,
worth the ~30 min. Traced the 3.0.4 logic by hand before coding (the
"bump patch first if going from a release straight to a prerelease"
behavior isn't obvious from the name alone). Fuzzed clean.
