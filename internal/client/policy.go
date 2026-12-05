package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// policyPath addresses the policy of a Repository, an Organization (org) or, with neither, your account.
func policyPath(repoSlug, org string) (string, error) {
	switch {
	case repoSlug != "":
		o, n, err := splitRepo(repoSlug)
		if err != nil {
			return "", err
		}
		return "/repos/" + esc(o) + "/" + esc(n) + "/policy", nil
	case org != "":
		return "/orgs/" + esc(org) + "/policy", nil
	}
	return "/user/policy", nil
}

type policyDoc struct {
	Scope    string `json:"scope"`
	Version  int    `json:"version"`
	Document string `json:"document"`
}

// AgentPolicyGet prints the stored policy document as TOML (or JSON with --json).
func AgentPolicyGet(ctx context.Context, hostFlag, repoSlug, org string, w io.Writer, o output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	path, err := policyPath(repoSlug, org)
	if err != nil {
		return err
	}
	var doc map[string]any
	if err := s.Client.Do(ctx, "GET", path, nil, &doc); err != nil {
		return err
	}
	return output.Print(w, o, doc, func(w io.Writer) {
		text := fmt.Sprint(doc["document"])
		if text == "{}" || text == "" {
			fmt.Fprintf(w, "# no %v policy is set; the defaults apply (version %v)\n", doc["scope"], doc["version"])
			return
		}
		if t, err := domain.PolicyToTOML([]byte(text)); err == nil {
			text = t
		}
		fmt.Fprintf(w, "# %v policy, version %v\n%s", doc["scope"], doc["version"], text)
	})
}

// AgentPolicySet replaces the policy from a TOML or JSON file ("-" reads standard input). The current version is
// read first and sent as If-Match, so a concurrent edit is refused instead of overwritten.
func AgentPolicySet(ctx context.Context, hostFlag, repoSlug, org, file string, in io.Reader, w io.Writer, o output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	path, err := policyPath(repoSlug, org)
	if err != nil {
		return err
	}
	var data []byte
	if file == "-" {
		data, err = io.ReadAll(in)
	} else {
		data, err = os.ReadFile(file)
	}
	if err != nil {
		return err
	}
	body, err := domain.PolicyFromText(string(data))
	if err != nil {
		return err
	}
	var cur policyDoc
	if err := s.Client.Do(ctx, "GET", path, nil, &cur); err != nil {
		return err
	}
	var out policyDoc
	if err := s.Client.DoWith(ctx, "PUT", path, map[string]string{"If-Match": strconv.Itoa(cur.Version)}, json.RawMessage(body), &out); err != nil {
		return err
	}
	return output.Print(w, o, out, func(w io.Writer) {
		fmt.Fprintf(w, "policy updated to version %d\n", out.Version)
	})
}

// AgentPolicyExplain asks what an Agent may do and prints the decision per path.
func AgentPolicyExplain(ctx context.Context, hostFlag, repoSlug, agent, action, ref, paths string, w io.Writer, o output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	if repoSlug == "" {
		return fmt.Errorf("--repo is required")
	}
	path, err := policyPath(repoSlug, "")
	if err != nil {
		return err
	}
	q := []string{"principal=" + esc(agent), "action=" + esc(action)}
	if ref != "" {
		q = append(q, "ref="+esc(ref))
	}
	if paths != "" {
		q = append(q, "paths="+esc(paths))
	}
	var ex struct {
		Agent   string `json:"agent"`
		Tier    string `json:"tier"`
		Action  string `json:"action"`
		Allow   bool   `json:"allow"`
		Paused  bool   `json:"paused"`
		Results []struct {
			Subject string `json:"subject"`
			Allow   bool   `json:"allow"`
			Rule    string `json:"rule"`
			Detail  string `json:"detail"`
			Match   string `json:"match"`
		} `json:"results"`
		Quota []struct {
			Name        string `json:"name"`
			Used, Limit int
		} `json:"quota"`
	}
	if err := s.Client.Do(ctx, "GET", path+"/explain?"+strings.Join(q, "&"), nil, &ex); err != nil {
		return err
	}
	return output.Print(w, o, ex, func(w io.Writer) {
		verdict := "DENIED"
		if ex.Allow {
			verdict = "allowed"
		}
		fmt.Fprintf(w, "%s may %s here: %s (tier %s)\n", ex.Agent, ex.Action, verdict, ex.Tier)
		for _, r := range ex.Results {
			mark := "ok  "
			if !r.Allow {
				mark = "deny"
			}
			sub := r.Subject
			if sub == "" {
				sub = "(action)"
			}
			line := fmt.Sprintf("  %s %s", mark, sub)
			if r.Rule != "" {
				line += "  " + r.Rule
			}
			if r.Match != "" {
				line += "  [" + r.Match + "]"
			}
			fmt.Fprintf(w, "%s\n      %s\n", line, r.Detail)
		}
	})
}
