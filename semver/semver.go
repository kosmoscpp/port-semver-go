// Package semver ports python-semver (https://github.com/python-semver/python-semver)
// to Go. Grammar and precedence rules follow the official SemVer 2.0.0 spec
// (https://semver.org). Bump behavior is a first guess based on the spec —
// VERIFY against the real python-semver via the differential fuzz harness
// and correct here if it diverges. Note any correction in DECISIONS.md.
package semver

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Version represents a parsed semantic version.
type Version struct {
	Major, Minor, Patch uint64
	Prerelease          string
	Build                string
}

// Official semver.org regex, adapted for Go's RE2 engine (named groups supported).
var semverRegex = regexp.MustCompile(
	`^(?P<major>0|[1-9]\d*)\.(?P<minor>0|[1-9]\d*)\.(?P<patch>0|[1-9]\d*)` +
		`(?:-(?P<prerelease>(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)(?:\.(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*))*))?` +
		`(?:\+(?P<build>[0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*))?$`,
)

// Parse parses a version string per SemVer 2.0.0. Returns an error for any
// string that doesn't match the spec grammar exactly.
func Parse(s string) (*Version, error) {
	m := semverRegex.FindStringSubmatch(s)
	if m == nil {
		return nil, fmt.Errorf("invalid semantic version: %q", s)
	}
	groups := map[string]string{}
	for i, name := range semverRegex.SubexpNames() {
		if i != 0 && name != "" {
			groups[name] = m[i]
		}
	}
	major, err := strconv.ParseUint(groups["major"], 10, 64)
	if err != nil {
		return nil, err
	}
	minor, err := strconv.ParseUint(groups["minor"], 10, 64)
	if err != nil {
		return nil, err
	}
	patch, err := strconv.ParseUint(groups["patch"], 10, 64)
	if err != nil {
		return nil, err
	}
	return &Version{
		Major:      major,
		Minor:      minor,
		Patch:      patch,
		Prerelease: groups["prerelease"],
		Build:      groups["build"],
	}, nil
}

// String renders the version back to its canonical text form.
func (v *Version) String() string {
	s := fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
	if v.Prerelease != "" {
		s += "-" + v.Prerelease
	}
	if v.Build != "" {
		s += "+" + v.Build
	}
	return s
}

// Compare returns -1, 0, or 1 per SemVer precedence rules.
// Build metadata is NOT considered (per spec, section 10).
func (v *Version) Compare(o *Version) int {
	if c := compareUint(v.Major, o.Major); c != 0 {
		return c
	}
	if c := compareUint(v.Minor, o.Minor); c != 0 {
		return c
	}
	if c := compareUint(v.Patch, o.Patch); c != 0 {
		return c
	}
	return comparePrerelease(v.Prerelease, o.Prerelease)
}

func compareUint(a, b uint64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

// comparePrerelease implements semver.org's prerelease precedence:
// a version WITHOUT a prerelease has higher precedence than one WITH one.
// Otherwise compare dot-separated identifiers left to right; numeric
// identifiers compare numerically and always have lower precedence than
// alphanumeric identifiers; more fields (with all preceding equal) wins.
func comparePrerelease(a, b string) int {
	if a == "" && b == "" {
		return 0
	}
	if a == "" {
		return 1
	}
	if b == "" {
		return -1
	}
	aParts := strings.Split(a, ".")
	bParts := strings.Split(b, ".")
	for i := 0; i < len(aParts) && i < len(bParts); i++ {
		if c := compareIdentifier(aParts[i], bParts[i]); c != 0 {
			return c
		}
	}
	return compareUint(uint64(len(aParts)), uint64(len(bParts)))
}

func compareIdentifier(a, b string) int {
	aNum, aErr := strconv.ParseUint(a, 10, 64)
	bNum, bErr := strconv.ParseUint(b, 10, 64)
	aIsNum, bIsNum := aErr == nil, bErr == nil
	switch {
	case aIsNum && bIsNum:
		return compareUint(aNum, bNum)
	case aIsNum && !bIsNum:
		return -1
	case !aIsNum && bIsNum:
		return 1
	default:
		return strings.Compare(a, b)
	}
}

// IsValid reports whether s is a valid SemVer 2.0.0 string.
func IsValid(s string) bool {
	_, err := Parse(s)
	return err == nil
}

// --- Bump functions ---
// TODO verify against python-semver: some libraries finalize (strip
// prerelease/build) WITHOUT incrementing the number when a prerelease is
// present, rather than always incrementing. Check via fuzzing and fix.

func (v *Version) BumpMajor() *Version {
	return &Version{Major: v.Major + 1, Minor: 0, Patch: 0}
}

func (v *Version) BumpMinor() *Version {
	return &Version{Major: v.Major, Minor: v.Minor + 1, Patch: 0}
}

func (v *Version) BumpPatch() *Version {
	return &Version{Major: v.Major, Minor: v.Minor, Patch: v.Patch + 1}
}

// FinalizeVersion strips prerelease and build metadata without incrementing
// anything — mirrors python-semver's Version.finalize_version().
func (v *Version) FinalizeVersion() *Version {
return &Version{Major: v.Major, Minor: v.Minor, Patch: v.Patch}
}

// incrementLastNumber increments the last run of digits found in s,
// leaving everything else untouched. Mirrors python-semver's internal
// _increment_string helper.
func incrementLastNumber(s string) string {
re := regexp.MustCompile(`\d+`)
 matches := re.FindAllStringIndex(s, -1)
 if len(matches) == 0 {
  return s
 }
last := matches[len(matches)-1]
 digits := s[last[0]:last[1]]
 width := len(digits)
 n, _ := strconv.ParseUint(digits, 10, 64)
 n++
 newDigits := fmt.Sprintf("%0*d", width, n)
 return s[:last[0]] + newDigits + s[last[1]:]
}

// BumpPrerelease increments the prerelease identifier, starting one at
// "<token>.0" if none exists yet. Mirrors python-semver's bump_prerelease.
// TODO verify exact behavior against python-semver via fuzzing — this is
// a best-effort implementation from the spec's general pattern, not a
// line-by-line port of their source.
func (v *Version) BumpPrerelease(token string) *Version {
 var pre string
 switch {
 case v.Prerelease != "":
  pre = v.Prerelease
 case token == "":
  pre = "0"
 default:
  pre = token + ".0"
 }
 return &Version{Major: v.Major, Minor: v.Minor, Patch: v.Patch, Prerelease: incrementLastNumber(pre)}
}

// BumpBuild increments the build metadata identifier, same pattern as
// BumpPrerelease. TODO verify against python-semver via fuzzing.
func (v *Version) BumpBuild(token string) *Version {
 var build string
 switch {
 case v.Build != "":
  build = v.Build
 case token == "":
  build = "0"
 default:
  build = token + ".0"
 }
 return &Version{Major: v.Major, Minor: v.Minor, Patch: v.Patch, Prerelease: v.Prerelease, Build: incrementLastNumber(build)}
}

// NextVersion mirrors python-semver 3.0.4's Version.next_version().
// part must be one of "major", "minor", "patch", "prerelease".
func (v *Version) NextVersion(part string, prereleaseToken string) (*Version, error) {
 switch part {
 case "major", "minor", "patch", "prerelease":
  // valid
 default:
  return nil, fmt.Errorf("invalid part: %q, expected one of major, minor, patch, prerelease", part)
 }

 hasPrereleaseOrBuild := v.Prerelease != "" || v.Build != ""
 if hasPrereleaseOrBuild && (part == "patch" ||
  (part == "minor" && v.Patch == 0) ||
  (part == "major" && v.Minor == 0 && v.Patch == 0)) {
  return &Version{Major: v.Major, Minor: v.Minor, Patch: v.Patch}, nil
 }

 switch part {
 case "major":
  return v.BumpMajor(), nil
 case "minor":
  return v.BumpMinor(), nil
 case "patch":
  return v.BumpPatch(), nil
 default: // prerelease
  version := v
  if version.Prerelease == "" {
   version = version.BumpPatch()
  }
  return version.BumpPrerelease(prereleaseToken), nil
 }
}
