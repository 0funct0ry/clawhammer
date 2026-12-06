package issue

import (
	"reflect"
	"testing"
)

func TestParseQuery(t *testing.T) {
	f := ParseQuery(`is:open label:bug "retry logic" assignee:@me milestone:"v1.2" sort:created timeout`, "dan")
	if f.State != "open" || f.Kind != "issue" || !reflect.DeepEqual(f.Labels, []string{"bug"}) ||
		!reflect.DeepEqual(f.Phrases, []string{"retry logic"}) || f.Assignee != "dan" || f.Milestone != "v1.2" ||
		f.Sort != "created" || !reflect.DeepEqual(f.Terms, []string{"timeout"}) || f.Empty {
		t.Fatalf("%+v", f)
	}
	if f := ParseQuery("lease:held", "x"); f.Empty || !f.LeaseHeld {
		t.Fatal("lease:held must set LeaseHeld")
	}
	if !ParseQuery("plan:proposed", "x").Empty {
		t.Fatal("plan must match nothing")
	}
	if !ParseQuery("assignee:@me", "").Empty {
		t.Fatal("@me without viewer must match nothing")
	}
	if g := ParseQuery("is:pr author:scout", ""); g.Kind != "pr" || g.Author != "scout" {
		t.Fatalf("%+v", g)
	}
	if g := ParseQuery("is:closed foo:bar", ""); g.State != "closed" || !reflect.DeepEqual(g.Terms, []string{"foo:bar"}) {
		t.Fatalf("%+v", g)
	}
}

func TestClosingNumbersAndTemplate(t *testing.T) {
	got := ClosingNumbers("Fix retry\n\nFixes #12, closes #3 and resolved: #7; see #99")
	if !reflect.DeepEqual(got, []int{12, 3, 7}) {
		t.Fatalf("%v", got)
	}
	tpl := parseTemplate("---\nname: Bug report\nabout: Something broke\nlabels: [bug, \"help wanted\"]\n---\n## Steps\n")
	if tpl.Name != "Bug report" || !reflect.DeepEqual(tpl.Labels, []string{"bug", "help wanted"}) || tpl.Body != "## Steps\n" {
		t.Fatalf("%+v", tpl)
	}
}

func TestParseQueryDashboardTokens(t *testing.T) {
	f := ParseQuery("is:open review-requested:@me reviewed-by:bob mentions:@me repo:Acme/Demo", "sarah")
	if f.ReviewRequested != "sarah" || f.ReviewedBy != "bob" || f.Mentions != "sarah" || f.RepoPath != "acme/demo" || len(f.Terms) != 0 {
		t.Fatalf("%+v", f)
	}
	if f := ParseQuery("mentions:@me", ""); !f.Empty {
		t.Fatal("anonymous @me must match nothing")
	}
}
