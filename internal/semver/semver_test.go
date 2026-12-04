package semver

import "testing"

func TestParse(t *testing.T) {
	ok := []string{"1.2.3", "v1.2.3", "V1.2.3", "0.0.0", "1.0.0-rc.1", "1.0.0-alpha.beta", "1.0.0+build.5", "1.0.0-0.3.7", "1.0.0-x-y-z.--",
		"99999999999999999999999.1.0"}
	for _, s := range ok {
		if _, valid := Parse(s); !valid {
			t.Errorf("Parse(%q) should be valid", s)
		}
	}
	bad := []string{"", "1", "v1", "1.2", "01.2.3", "1.02.3", "1.2.03", "1.2.3-", "1.2.3-01", "1.2.3-a..b", "1.2.3+", "a.b.c", "1.2.3.4", "vv1.2.3", " 1.2.3"}
	for _, s := range bad {
		if _, valid := Parse(s); valid {
			t.Errorf("Parse(%q) should be invalid", s)
		}
	}
}

func TestCompare(t *testing.T) {
	// ascending order per semver.org section 11 plus overflow and build metadata
	order := []string{
		"1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-alpha.beta", "1.0.0-beta", "1.0.0-beta.2", "1.0.0-beta.11", "1.0.0-rc.1",
		"1.0.0", "1.0.1", "1.1.0", "2.0.0", "10.0.0", "99999999999999999999.0.0", "100000000000000000000.0.0",
	}
	for i := range order {
		for j := range order {
			a, _ := Parse(order[i])
			b, _ := Parse(order[j])
			want := 0
			if i < j {
				want = -1
			} else if i > j {
				want = 1
			}
			if got := Compare(a, b); got != want {
				t.Errorf("Compare(%s,%s)=%d want %d", order[i], order[j], got, want)
			}
		}
	}
	a, _ := Parse("1.0.0+a")
	b, _ := Parse("v1.0.0+b")
	if Compare(a, b) != 0 {
		t.Error("build metadata must be ignored")
	}
	if !func() bool { v, _ := Parse("v1.0.0-rc.1"); return v.Prerelease() }() {
		t.Error("rc is a prerelease")
	}
}
