package notify

import (
	"reflect"
	"testing"
)

func TestParseMentions(t *testing.T) {
	cases := map[string][]Mentioned{
		"hi @mira and @Bob":                       {{"mira", ""}, {"bob", ""}},
		"ping @acme/core please":                  {{"acme", "core"}},
		"mail a@b.com is not a mention":           nil,
		"`@code` and ```\n@block\n``` done @real": {{"real", ""}},
		"~~~\n@tilde\n~~~ @after":                 {{"after", ""}},
		"@mira @mira":                             {{"mira", ""}},
		"path/@scoped is not one":                 nil,
		"(@mira) and \"@bob\"":                    {{"mira", ""}, {"bob", ""}},
	}
	for in, want := range cases {
		if got := ParseMentions(in); !reflect.DeepEqual(got, want) {
			t.Errorf("%q: got %v want %v", in, got, want)
		}
	}
}
