package mcp

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// toolError is the compact JSON body of an isError result (D5).
type toolError struct {
	Rule    string `json:"rule"`
	Message string `json:"message"`
	Hint    string `json:"hint,omitempty"`
	Status  int    `json:"status,omitempty"`
	Retry   int    `json:"retry_after,omitempty"`
}

func (e *toolError) Error() string { return e.Rule + ": " + e.Message }

// protoError is a JSON-RPC level failure (-32602): bad arguments only.
type protoError struct{ msg string }

func (e *protoError) Error() string { return e.msg }

func invalidArg(msg string) error { return &protoError{msg: msg} }

// hints is the one-line fix table keyed by rule (≤ 160 chars each).
var hints = map[string]string{
	"token.scope_missing":  "create a token with the scope the tool needs (see whoami)",
	"auth.scope":           "create a token with the missing scope (see whoami)",
	"repo.mirror_readonly": "this Repository is a Mirror",
	"repo.archived":        "this Repository is archived; unarchive it first",
	"feature.disabled":     "this feature is switched off for the Repository",
	"pull.head_changed":    "the head moved; re-read the PR with pr_get and retry with the new head sha",
	"pull.stale":           "re-read the PR with pr_get and retry with the new etag",
	"issue.stale":          "re-read the Issue with issue_get and retry with the new etag",
	"rate.limited":         "slow down and retry after the given seconds",
	// Autonomy Policy rules (M21); the same codes as Git and REST.
	"policy.tier":           "the Agent's autonomy tier does not allow this; ask the Sponsor, or call policy_explain",
	"policy.branch":         "push to your own branch (agent/<slug>/...) and open a draft Pull Request; see policy_explain",
	"policy.path.deny":      "this path is off limits to Agents; call policy_explain for the matching rule",
	"policy.path.protected": "change protected paths on your own branch and open a Pull Request a User approves",
	"policy.merge":          "a User must merge this Pull Request; see policy_explain for the merge limits",
	"policy.human_approval": "ask a User with write access to approve the Pull Request",
	"pipeline.trigger":      "the policy does not let this Agent trigger Runs here; see policy_explain",
	"agent.paused":          "this Agent is paused; its Sponsor must resume it",
	"lease.conflict":        "another Principal holds this target; pick other work or retry after the expiry (see lease_list)",
	"lease.required":        "claim the Issue's Lease first with lease_claim (require.issue_lease is on)",
	"plan.required":         "no approved Plan covers this Issue; call plan_submit and wait for a User to approve it (subscribe to the plan resource)",
	"plan.scope":            "the push touches files outside the approved Plan; call plan_submit with a revised Plan that lists them",
	"trajectory.invalid":    "fix the JSON Lines line named in the message; the first line is the clawhammer.trajectory/v1 header",
	"trajectory.too_large":  "shorten the Trajectory (drop tool_result bodies) and upload again",
	"agent.capability":      "the Agent lacks the needed capability; ask the Sponsor to grant it",
	"quota.api_calls":       "slow down and retry after the given seconds",
	"quota.pushes":          "wait for the hourly pushes quota to free up, or batch commits into one push",
	"quota.open_prs":        "finish or close an open Pull Request first",
	"quota.concurrent_runs": "wait for a running Run to finish",
	"quota.runner_minutes":  "the daily Runner minutes are used up; retry tomorrow or ask the Sponsor",
}

const genericHint = "check the arguments, or whether the token has the needed scope and role"

// mapError converts any service/REST error into a toolError (or protoError).
func mapError(err error, requestID string) error {
	var pe *protoError
	if errors.As(err, &pe) {
		return pe
	}
	var te *toolError
	if errors.As(err, &te) {
		return te
	}
	var de *domain.Error
	if errors.As(err, &de) {
		te := &toolError{Rule: de.Rule, Message: de.Msg, Status: statusOf(de), Retry: de.RetryAfter}
		te.Hint = hints[de.Rule]
		if te.Hint == "" {
			te.Hint = genericHint
		}
		return te
	}
	return &toolError{Rule: "internal", Message: "internal error", Hint: "retry or report request id " + requestID, Status: http.StatusInternalServerError}
}

func statusOf(de *domain.Error) int {
	switch {
	case errors.Is(de.Kind, domain.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(de.Kind, domain.ErrConflict):
		return http.StatusConflict
	case errors.Is(de.Kind, domain.ErrInvalid):
		return http.StatusUnprocessableEntity
	case errors.Is(de.Kind, domain.ErrDenied):
		return http.StatusForbidden
	case errors.Is(de.Kind, domain.ErrTooLarge):
		return http.StatusRequestEntityTooLarge
	case errors.Is(de.Kind, domain.ErrUnavailable):
		return http.StatusServiceUnavailable
	case errors.Is(de.Kind, domain.ErrLocked):
		return http.StatusLocked
	case errors.Is(de.Kind, domain.ErrQuota):
		return http.StatusTooManyRequests
	}
	return http.StatusInternalServerError
}

func (e *toolError) text() string {
	b, _ := json.Marshal(e)
	return string(b)
}

func rateLimited(retry int) *toolError {
	return &toolError{Rule: "rate.limited", Message: fmt.Sprintf("too many calls; retry in %ds", retry), Hint: hints["rate.limited"], Status: http.StatusTooManyRequests, Retry: retry}
}
