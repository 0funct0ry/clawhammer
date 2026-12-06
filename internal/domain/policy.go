package domain

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"time"
)

// Autonomy tiers (SPEC §14.3). Off may only read; suggest works on its own branches; act may push to allowed paths.
const (
	TierOff     = "off"
	TierSuggest = "suggest"
	TierAct     = "act"
)

// Policy scopes.
const (
	PolicyScopeOwner = "owner"
	PolicyScopeRepo  = "repo"
)

// PolicyBranches are the branch rules of a Policy.
type PolicyBranches struct {
	OwnPrefix string   `json:"own_prefix"`
	PushAllow []string `json:"push_allow"`
}

// PolicyPaths are the path lists of a Policy. Precedence is deny > protected > allow.
type PolicyPaths struct {
	Allow     []string `json:"allow"`
	Protected []string `json:"protected"`
	Deny      []string `json:"deny"`
	// PlanSlack are extra globs a Plan-scoped push may touch beyond the Plan's file list (SPEC §14.6).
	PlanSlack []string `json:"plan_slack"`
}

// PolicyRequire are the process requirements of a Policy.
type PolicyRequire struct {
	PlanBeforeCode       bool `json:"plan_before_code"`
	IssueLease           bool `json:"issue_lease"`
	GeneratedByTrailer   bool `json:"generated_by_trailer"`
	HumanApprovalOnMerge bool `json:"human_approval_on_merge"`
	PlanAutoApproveLines int  `json:"plan_auto_approve_lines,omitempty"`
}

// PolicyMerge are the merge rules of a Policy.
type PolicyMerge struct {
	Allowed         bool     `json:"allowed"`
	Strategies      []string `json:"strategies"`
	MaxChangedLines int      `json:"max_changed_lines"`
}

// PolicyRuns are the Run rules of a Policy.
type PolicyRuns struct {
	Trigger bool `json:"trigger"`
	Secrets bool `json:"secrets"`
}

// PolicyQuota are the quotas of a Policy; zero means unlimited.
type PolicyQuota struct {
	APICallsPerHour     int `json:"api_calls_per_hour"`
	PushesPerHour       int `json:"pushes_per_hour"`
	RunnerMinutesPerDay int `json:"runner_minutes_per_day"`
	ConcurrentRuns      int `json:"concurrent_runs"`
	OpenPRs             int `json:"open_prs"`
}

// PolicyRunaway configures the runaway guard.
type PolicyRunaway struct {
	SameFailureStreak int    `json:"same_failure_streak"`
	Action            string `json:"action"`
}

// Policy is the effective Autonomy Policy document (SPEC §14.3).
type Policy struct {
	Tier      string         `json:"tier"`
	Branches  PolicyBranches `json:"branches"`
	Paths     PolicyPaths    `json:"paths"`
	Require   PolicyRequire  `json:"require"`
	Merge     PolicyMerge    `json:"merge"`
	Runs      PolicyRuns     `json:"runs"`
	Quota     PolicyQuota    `json:"quota"`
	Runaway   PolicyRunaway  `json:"runaway"`
	Overrides []any          `json:"overrides,omitempty"`
}

// DefaultPolicy is the instance default policy for a tier: closed paths, no merge, no Secrets.
func DefaultPolicy(tier string) Policy {
	if tier == "" {
		tier = TierSuggest
	}
	return Policy{
		Tier:     tier,
		Branches: PolicyBranches{OwnPrefix: "agent/{agent}/", PushAllow: []string{"agent/**", "fix/**"}},
		Paths: PolicyPaths{
			Allow:     []string{"src/**", "internal/**", "tests/**", "docs/**"},
			Protected: []string{".clawhammer/**", "Dockerfile", "go.mod", "**/*.lock", "AGENTS.md"},
			Deny:      []string{"deploy/prod/**", "**/*.pem"},
			PlanSlack: []string{"**/*_test.*", "tests/**"},
		},
		Require: PolicyRequire{PlanBeforeCode: false, GeneratedByTrailer: false, HumanApprovalOnMerge: true},
		Merge:   PolicyMerge{Allowed: false, Strategies: []string{"squash"}, MaxChangedLines: 400},
		Runs:    PolicyRuns{Trigger: true, Secrets: false},
		Quota:   PolicyQuota{APICallsPerHour: 3000, PushesPerHour: 30, RunnerMinutesPerDay: 120, ConcurrentRuns: 2, OpenPRs: 5},
		Runaway: PolicyRunaway{SameFailureStreak: 4, Action: "pause"},
	}
}

// ValidateDocument checks a (possibly partial) policy document and returns the first problem.
func ValidateDocument(raw []byte) error {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return Err(ErrInvalid, "policy.invalid", "policy is not valid: "+err.Error())
	}
	known := []string{"tier", "branches", "paths", "require", "merge", "runs", "quota", "runaway", "overrides"}
	for k := range m {
		if !slices.Contains(known, k) {
			return Err(ErrInvalid, "policy.invalid", fmt.Sprintf("unknown key %q", k))
		}
	}
	if t, ok := m["tier"]; ok {
		if s, _ := t.(string); s != TierOff && s != TierSuggest && s != TierAct {
			return Err(ErrInvalid, "policy.invalid", `tier must be "off", "suggest" or "act"`)
		}
	}
	if r, ok := m["runaway"].(map[string]any); ok {
		if a, ok := r["action"]; ok && a != "pause" {
			return Err(ErrInvalid, "policy.invalid", `runaway.action must be "pause"`)
		}
	}
	var p Policy
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return Err(ErrInvalid, "policy.invalid", "policy is not valid: "+err.Error())
	}
	if ov, ok := m["overrides"].([]any); ok {
		for _, o := range ov {
			om, _ := o.(map[string]any)
			if om == nil {
				return Err(ErrInvalid, "policy.invalid", "overrides entries must be objects")
			}
			if _, ok := om["agents"]; !ok {
				return Err(ErrInvalid, "policy.invalid", "each override needs an agents list")
			}
		}
	}
	return nil
}

// MergePolicy merges documents key-wise over the base: objects merge recursively, arrays and scalars replace.
// The per-Agent overrides of the merged document are applied for slug (if not empty) and removed.
func MergePolicy(base Policy, slug string, docs ...[]byte) (Policy, error) {
	bj, _ := json.Marshal(base)
	var m map[string]any
	_ = json.Unmarshal(bj, &m)
	var overrides []any
	for _, d := range docs {
		if len(d) == 0 {
			continue
		}
		var o map[string]any
		if err := json.Unmarshal(d, &o); err != nil {
			return base, Err(ErrInvalid, "policy.invalid", err.Error())
		}
		if ov, ok := o["overrides"].([]any); ok {
			overrides = append(overrides, ov...)
			delete(o, "overrides")
		}
		deepMerge(m, o)
	}
	if slug != "" {
		for _, ov := range overrides {
			om, _ := ov.(map[string]any)
			agents, _ := om["agents"].([]any)
			match := false
			for _, a := range agents {
				if s, _ := a.(string); s == slug {
					match = true
				}
			}
			if match {
				delete(om, "agents")
				deepMerge(m, om)
			}
		}
	}
	out, _ := json.Marshal(m)
	var p Policy
	if err := json.Unmarshal(out, &p); err != nil {
		return base, Err(ErrInvalid, "policy.invalid", err.Error())
	}
	return p, nil
}

func deepMerge(dst, src map[string]any) {
	for k, v := range src {
		if sm, ok := v.(map[string]any); ok {
			if dm, ok := dst[k].(map[string]any); ok {
				deepMerge(dm, sm)
				continue
			}
		}
		dst[k] = v
	}
}

// StoredPolicy is a policy document at one scope with its version (the ETag).
type StoredPolicy struct {
	ID        string          `json:"-"`
	ScopeKind string          `json:"scope_kind"`
	ScopeID   string          `json:"scope_id"`
	Document  json.RawMessage `json:"document"`
	Version   int             `json:"version"`
	UpdatedBy string          `json:"updated_by"`
	UpdatedAt time.Time       `json:"updated_at"`
}
