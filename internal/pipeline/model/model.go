// Package model is the Go model of a Pipeline file (SPEC §13.2). Both the
// YAML and the TOML decoder fill these types through the parse package's
// binder, which reads the `pipeline` struct tags. The doc comments on every
// exported type and field are the source of the JSON Schema `description`s.
package model

import "regexp"

// Name patterns shared by the validator and the schema generator.
var (
	JobKeyRe   = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,63}$`)
	AxisNameRe = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)
	EnvNameRe  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

// Pipeline is one Pipeline file: `.clawhammer/pipeline.*` or `.clawhammer/pipelines/*.*`.
type Pipeline struct {
	// Version is the schema version. It must be 1.
	Version int `pipeline:"version,required" json:"version" enum:"1"`
	// Name is the display name. Default: the file stem.
	Name Expr `pipeline:"name" json:"name,omitempty"`
	// On lists the triggers. Absent means the Pipeline can only be started manually.
	On *Triggers `pipeline:"on" json:"on,omitempty"`
	// Env is the environment for every Job.
	Env OrderedMap[Expr] `pipeline:"env" json:"env,omitempty"`
	// Defaults holds values inherited by every Job.
	Defaults *Defaults `pipeline:"defaults" json:"defaults,omitempty"`
	// Concurrency limits simultaneous Runs of this Pipeline.
	Concurrency *Concurrency `pipeline:"concurrency" json:"concurrency,omitempty"`
	// Jobs are the units of work, keyed by Job key. At least one is required.
	Jobs OrderedMap[Job] `pipeline:"jobs,required" json:"jobs"`
	// Release attaches artifacts to a Release when a tag Run succeeds.
	Release *Release `pipeline:"release" json:"release,omitempty"`
}

// Triggers lists what starts a Run.
type Triggers struct {
	// Push fires on an accepted push, per ref. An empty table matches every branch and tag.
	Push *PushTrigger `pipeline:"push" json:"push,omitempty"`
	// PullRequest fires on Pull Request events; Runs use the PR head SHA.
	PullRequest *PullRequestTrigger `pipeline:"pull_request" json:"pull_request,omitempty"`
	// Schedule fires on cron schedules.
	Schedule []Schedule `pipeline:"schedule" json:"schedule,omitempty"`
	// Manual allows starting a Run from the UI, API, CLI or MCP.
	Manual *ManualTrigger `pipeline:"manual" json:"manual,omitempty"`
	// Webhook fires on a signed HTTP POST.
	Webhook *WebhookTrigger `pipeline:"webhook" json:"webhook,omitempty"`
	// Agent allows an Agent to request a Run through the API or MCP.
	Agent *AgentTrigger `pipeline:"agent" json:"agent,omitempty"`
}

// PushTrigger filters push events.
type PushTrigger struct {
	// Branches are branch-name globs; `!` negates, last match wins.
	Branches []string `pipeline:"branches" json:"branches,omitempty"`
	// Tags are tag-name globs; `!` negates, last match wins.
	Tags []string `pipeline:"tags" json:"tags,omitempty"`
	// Paths are changed-path globs; the push is selected when at least one changed path matches.
	Paths []string `pipeline:"paths" json:"paths,omitempty"`
	// PathsIgnore are changed-path globs that never select a push.
	PathsIgnore []string `pipeline:"paths_ignore" json:"paths_ignore,omitempty"`
}

// PullRequestTrigger filters Pull Request events.
type PullRequestTrigger struct {
	// Branches are globs matched against the base branch.
	Branches []string `pipeline:"branches" json:"branches,omitempty"`
	// Paths are globs matched against files changed by the Pull Request.
	Paths []string `pipeline:"paths" json:"paths,omitempty"`
	// Types are the Pull Request events that fire. Default: opened, synchronized, reopened.
	Types []string `pipeline:"types" json:"types,omitempty" enum:"opened,synchronized,reopened,ready" enumcode:"trigger.types.unknown"`
}

// Schedule is one cron entry.
type Schedule struct {
	// Cron is a standard 5-field cron expression; the minimum interval is 5 minutes.
	Cron string `pipeline:"cron,required" json:"cron"`
	// Timezone is an IANA time zone name. Default: UTC.
	Timezone string `pipeline:"timezone" json:"timezone,omitempty"`
	// Branch is the branch to run on. Default: the default branch.
	Branch string `pipeline:"branch" json:"branch,omitempty"`
}

// ManualTrigger declares manual dispatch and its inputs.
type ManualTrigger struct {
	// Inputs are the values a user supplies when dispatching.
	Inputs OrderedMap[Input] `pipeline:"inputs" json:"inputs,omitempty"`
}

// Input is one manual-dispatch input.
type Input struct {
	// Type is the input type.
	Type string `pipeline:"type,required" json:"type" enum:"string,bool,choice,number" enumcode:"trigger.input.invalid"`
	// Default is used when the input is not supplied; it must match Type.
	Default any `pipeline:"default" json:"default,omitempty"`
	// Options are the allowed values of a choice input.
	Options []string `pipeline:"options" json:"options,omitempty"`
	// Required makes the input mandatory when it has no default.
	Required bool `pipeline:"required" json:"required,omitempty"`
	// Description is shown next to the input.
	Description string `pipeline:"description" json:"description,omitempty"`
}

// WebhookTrigger configures the webhook trigger.
type WebhookTrigger struct {
	// Secret is the name of the Secret used to verify the HMAC-SHA256 signature.
	Secret string `pipeline:"secret" json:"secret,omitempty"`
}

// AgentTrigger configures the agent trigger.
type AgentTrigger struct {
	// Allowed enables Agent-requested Runs. Default: true when Agents are enabled.
	Allowed *bool `pipeline:"allowed" json:"allowed,omitempty"`
}

// Defaults holds values inherited by Jobs.
type Defaults struct {
	// Image is the default container image.
	Image Expr `pipeline:"image" json:"image,omitempty"`
	// Timeout is the default Job timeout.
	Timeout Duration `pipeline:"timeout" json:"timeout,omitzero"`
	// Shell is the Step shell.
	Shell string `pipeline:"shell" json:"shell,omitempty" enum:"sh,bash"`
	// Workdir is the default working directory.
	Workdir string `pipeline:"workdir" json:"workdir,omitempty"`
	// Runner is the default list of required Runner labels.
	Runner []string `pipeline:"runner" json:"runner,omitempty"`
}

// Concurrency limits simultaneous Runs.
type Concurrency struct {
	// Group is an expression; Runs with the same value are serialised. Empty means no group.
	Group Expr `pipeline:"group" json:"group,omitempty"`
	// CancelPrevious cancels a running Run in the same group when a new one starts.
	CancelPrevious bool `pipeline:"cancel_previous" json:"cancel_previous,omitempty"`
}

// Job is a unit of work executed in one Sandbox.
type Job struct {
	// Name is the display name; it may use `${ matrix.* }`.
	Name Expr `pipeline:"name" json:"name,omitempty"`
	// Image is the container image. Default: defaults.image, then the server default.
	Image Expr `pipeline:"image" json:"image,omitempty"`
	// Runner lists required Runner labels.
	Runner []string `pipeline:"runner" json:"runner,omitempty"`
	// Executor is `container` (default) or `shell`; shell only runs on Runners that allow it.
	Executor string `pipeline:"executor" json:"executor,omitempty" enum:"container,shell" enumcode:"job.executor.invalid"`
	// Needs lists Job keys that must succeed first. Cycles are errors.
	Needs []string `pipeline:"needs" json:"needs,omitempty"`
	// When is a condition; the Job is skipped when it is false.
	When Cond `pipeline:"when" json:"when,omitempty"`
	// Matrix expands the Job into a cartesian product of axes (at most 64 combinations).
	Matrix *Matrix `pipeline:"matrix" json:"matrix,omitempty"`
	// Env is the Job environment.
	Env OrderedMap[Expr] `pipeline:"env" json:"env,omitempty"`
	// Services are sidecar containers reachable by name.
	Services OrderedMap[Service] `pipeline:"services" json:"services,omitempty"`
	// Steps run in order. At least one is required.
	Steps []Step `pipeline:"steps,required" json:"steps"`
	// Cache lists caches restored before and saved after the Job.
	Cache []Cache `pipeline:"cache" json:"cache,omitempty"`
	// Artifacts lists files uploaded after the Job.
	Artifacts []Artifact `pipeline:"artifacts" json:"artifacts,omitempty"`
	// Reports are parsed into structured failures.
	Reports []Report `pipeline:"reports" json:"reports,omitempty"`
	// Timeout is the Job timeout. Default: defaults.timeout, then the server default.
	Timeout Duration `pipeline:"timeout" json:"timeout,omitzero"`
	// Resources limits the Sandbox.
	Resources *Resources `pipeline:"resources" json:"resources,omitempty"`
	// Checkout configures the repository checkout performed by the Runner.
	Checkout *Checkout `pipeline:"checkout" json:"checkout,omitempty"`
	// Retry is the number of automatic retries on infrastructure failure (0–3).
	Retry int `pipeline:"retry" json:"retry,omitempty"`
}

// Matrix declares axes plus optional include and exclude entries.
type Matrix struct {
	// Axes maps an axis name to its values (strings, numbers or booleans).
	Axes OrderedMap[[]any] `pipeline:"-" json:"axes,omitempty"`
	// Include adds combinations or extends matching ones.
	Include []OrderedMap[any] `pipeline:"-" json:"include,omitempty"`
	// Exclude removes matching combinations.
	Exclude []OrderedMap[any] `pipeline:"-" json:"exclude,omitempty"`
}

// Service is a sidecar container.
type Service struct {
	// Image is the container image.
	Image Expr `pipeline:"image,required" json:"image"`
	// Env is the service environment.
	Env OrderedMap[Expr] `pipeline:"env" json:"env,omitempty"`
	// Ports lists container ports to expose to the Job.
	Ports []int `pipeline:"ports" json:"ports,omitempty"`
	// Command overrides the image command.
	Command []string `pipeline:"command" json:"command,omitempty"`
	// Healthcheck is a command that reports readiness.
	Healthcheck *Healthcheck `pipeline:"healthcheck" json:"healthcheck,omitempty"`
}

// Healthcheck describes how to wait for a service.
type Healthcheck struct {
	// Command is the readiness command.
	Command []string `pipeline:"command,required" json:"command"`
	// Interval is the time between attempts.
	Interval Duration `pipeline:"interval" json:"interval,omitzero"`
	// Retries is the number of attempts.
	Retries int `pipeline:"retries" json:"retries,omitempty"`
}

// Step is one script run inside the Job's Sandbox.
type Step struct {
	// Name is the display name. Default: the first line of run.
	Name Expr `pipeline:"name" json:"name,omitempty"`
	// Run is the shell script.
	Run Expr `pipeline:"run,required" json:"run"`
	// Env overrides the Job environment for this Step.
	Env OrderedMap[Expr] `pipeline:"env" json:"env,omitempty"`
	// Workdir is the working directory for this Step.
	Workdir string `pipeline:"workdir" json:"workdir,omitempty"`
	// Timeout is the Step timeout.
	Timeout Duration `pipeline:"timeout" json:"timeout,omitzero"`
	// When is a condition; the Step is skipped when it is false.
	When Cond `pipeline:"when" json:"when,omitempty"`
	// ContinueOnError makes a failure of this Step not fail the Job.
	ContinueOnError bool `pipeline:"continue_on_error" json:"continue_on_error,omitempty"`
}

// Cache is a cached directory set.
type Cache struct {
	// Key is the cache key expression.
	Key Expr `pipeline:"key,required" json:"key"`
	// Paths are globs of cached files.
	Paths []string `pipeline:"paths,required" json:"paths"`
	// RestoreKeys are key prefixes tried when Key misses.
	RestoreKeys []string `pipeline:"restore_keys" json:"restore_keys,omitempty"`
}

// Artifact is a set of files uploaded after the Job.
type Artifact struct {
	// Name is the artifact name.
	Name Expr `pipeline:"name,required" json:"name"`
	// Paths are globs of files to upload.
	Paths []string `pipeline:"paths,required" json:"paths"`
	// When selects the Job outcomes that upload. Default: success.
	When string `pipeline:"when" json:"when,omitempty" enum:"always,success,failure" enumcode:"artifact.when.invalid"`
	// Expire is the retention time.
	Expire Duration `pipeline:"expire" json:"expire,omitzero"`
}

// Report is a test or lint result file.
type Report struct {
	// Format is the report format.
	Format string `pipeline:"format,required" json:"format" enum:"go-test-json,junit,sarif,tap,checkstyle,eslint-json,cargo-test-json" enumcode:"report.format.unknown"`
	// Path is the report file path.
	Path string `pipeline:"path,required" json:"path"`
}

// Resources limits the Sandbox.
type Resources struct {
	// CPUs is the CPU limit (greater than 0, at most 64).
	CPUs float64 `pipeline:"cpus" json:"cpus,omitempty"`
	// Memory is the memory limit, at least 16MiB.
	Memory Size `pipeline:"memory" json:"memory,omitzero"`
}

// Checkout configures the repository checkout.
type Checkout struct {
	// Depth is the clone depth. Default 1; 0 means full history.
	Depth *int `pipeline:"depth" json:"depth,omitempty"`
}

// Release attaches artifacts to a Release.
type Release struct {
	// Assets are globs "<artifact>/<path>" of files attached to the Release: the first segment matches Artifact names of the Run, the rest matches file paths inside the Artifact.
	Assets []Expr `pipeline:"assets" json:"assets,omitempty"`
	// Draft creates the Release as a draft.
	Draft bool `pipeline:"draft" json:"draft,omitempty"`
}
