package semver

import "testing"

func TestParseValid(t *testing.T) {
	cases := []string{
		"0.0.0", "1.2.3", "1.2.3-alpha", "1.2.3-alpha.1",
		"1.2.3+build.1", "1.2.3-alpha.1+build.1", "1.0.0-rc.1",
	}
	for _, s := range cases {
		v, err := Parse(s)
		if err != nil {
			t.Errorf("Parse(%q) unexpected error: %v", s, err)
			continue
		}
		if got := v.String(); got != s {
			t.Errorf("Parse(%q).String() = %q, want %q", s, got, s)
		}
	}
}

func TestParseInvalid(t *testing.T) {
	cases := []string{
		"", "1", "1.2", "01.2.3", "1.02.3", "1.2.03",
		"1.2.3-", "1.2.3+", "v1.2.3", "1.2.3.4", "-1.2.3",
	}
	for _, s := range cases {
		if _, err := Parse(s); err == nil {
			t.Errorf("Parse(%q) expected error, got none", s)
		}
	}
}

func TestCompareOrdering(t *testing.T) {
	// Ascending order per semver.org spec section 11 example.
	ordered := []string{
		"1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-alpha.beta",
		"1.0.0-beta", "1.0.0-beta.2", "1.0.0-beta.11",
		"1.0.0-rc.1", "1.0.0",
	}
	for i := 0; i < len(ordered)-1; i++ {
		a, _ := Parse(ordered[i])
		b, _ := Parse(ordered[i+1])
		if c := a.Compare(b); c != -1 {
			t.Errorf("Compare(%q, %q) = %d, want -1", ordered[i], ordered[i+1], c)
		}
		if c := b.Compare(a); c != 1 {
			t.Errorf("Compare(%q, %q) = %d, want 1", ordered[i+1], ordered[i], c)
		}
	}
}

func TestBuildMetadataIgnoredInCompare(t *testing.T) {
	a, _ := Parse("1.2.3+build.1")
	b, _ := Parse("1.2.3+build.2")
	if c := a.Compare(b); c != 0 {
		t.Errorf("build metadata should not affect precedence, got %d", c)
	}
}

func BenchmarkParse(b *testing.B) {
 for i := 0; i < b.N; i++ {
  Parse("1.2.3-alpha.1+build.5")
 }
}

func BenchmarkCompare(b *testing.B) {
 v1, _ := Parse("1.2.3-alpha.1")
 v2, _ := Parse("1.2.4-beta.2")
 b.ResetTimer()
 for i := 0; i < b.N; i++ {
  v1.Compare(v2)
 }
}
