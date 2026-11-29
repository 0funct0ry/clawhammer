package model

import "testing"

func TestParseDuration(t *testing.T) {
	ok := map[string]string{"90s": "1m30s", "1h30m": "1h30m0s", "7d": "168h0m0s", "20m": "20m0s"}
	for in, want := range ok {
		d, err := ParseDuration(in)
		if err != nil || d.D.String() != want {
			t.Errorf("%s: %v %v", in, d.D, err)
		}
	}
	for _, in := range []string{"", "0s", "31d", "abc", "5"} {
		if _, err := ParseDuration(in); err == nil {
			t.Errorf("%q should fail", in)
		}
	}
}

func TestParseSize(t *testing.T) {
	s, err := ParseSize("512MiB")
	if err != nil || s.Bytes != 512<<20 {
		t.Fatal(s, err)
	}
	if _, err := ParseSize("12MB"); err == nil {
		t.Fatal("MB should fail")
	}
}
