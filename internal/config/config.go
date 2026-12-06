// Package config loads clawhammer configuration with the precedence of
// SPEC §4.1: flags > environment (CLAWHAMMER_, "__" nesting) > file > defaults.
// The key set is the SPEC §4.2 reference; unknown keys are an error.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

// Config is the SPEC §4.2 reference configuration.
type Config struct {
	Server        Server        `mapstructure:"server"`
	HTTP          HTTP          `mapstructure:"http"`
	SSH           SSH           `mapstructure:"ssh"`
	Git           Git           `mapstructure:"git"`
	Repo          Repo          `mapstructure:"repo"`
	Web           Web           `mapstructure:"web"`
	Database      Database      `mapstructure:"database"`
	Storage       Storage       `mapstructure:"storage"`
	Auth          Auth          `mapstructure:"auth"`
	Runner        Runner        `mapstructure:"runner"`
	Pipelines     Pipelines     `mapstructure:"pipelines"`
	Releases      Releases      `mapstructure:"releases"`
	Archives      Archives      `mapstructure:"archives"`
	Events        Events        `mapstructure:"events"`
	Webhooks      Webhooks      `mapstructure:"webhooks"`
	Migrations    Migrations    `mapstructure:"migrations"`
	Mirrors       Mirrors       `mapstructure:"mirrors"`
	Notifications Notifications `mapstructure:"notifications"`
	Agents        Agents        `mapstructure:"agents"`
	Leases        Leases        `mapstructure:"leases"`
	Trajectories  Trajectories  `mapstructure:"trajectories"`
	MCP           MCP           `mapstructure:"mcp"`
	Metrics       Metrics       `mapstructure:"metrics"`
	Log           Log           `mapstructure:"log"`

	// NoMigrate skips automatic migrations on server start (flag only).
	NoMigrate bool `mapstructure:"-"`
	// File is the config file that was loaded ("" when running on defaults).
	File string `mapstructure:"-"`
}

// Server holds HTTP settings.
type Server struct {
	URL            string   `mapstructure:"url"`
	Listen         string   `mapstructure:"listen"`
	DataDir        string   `mapstructure:"data_dir"`
	TrustedProxies []string `mapstructure:"trusted_proxies"`
	TLSCert        string   `mapstructure:"tls_cert"`
	TLSKey         string   `mapstructure:"tls_key"`
	// Banner selects the startup banner: compact (default), full or off.
	Banner string `mapstructure:"banner"`
}

// HTTP holds HTTP behaviour limits.
type HTTP struct {
	// MaxSSE caps concurrent Server-Sent Events connections.
	MaxSSE int `mapstructure:"max_sse"`
}

// SSH holds the built-in SSH server settings (used from M4).
type SSH struct {
	Enabled   bool   `mapstructure:"enabled"`
	Listen    string `mapstructure:"listen"`
	HostKey   string `mapstructure:"host_key"`
	CloneHost string `mapstructure:"clone_host"`
}

// Git holds push limits and maintenance cadence (used from M3).
type Git struct {
	MaxPushSize   string `mapstructure:"max_push_size"`
	MaxObjects    int    `mapstructure:"max_objects"`
	MaxObjectSize string `mapstructure:"max_object_size"`
	MaxDeltaDepth int    `mapstructure:"max_delta_depth"`
	GCInterval    string `mapstructure:"gc_interval"`
	PruneGrace    string `mapstructure:"prune_grace"`
}

// Repo holds Repository lifecycle settings (M11).
type Repo struct {
	// RetentionDays is how long a deleted Repository can be restored before it is purged.
	RetentionDays int `mapstructure:"retention_days"`
}

// Web holds the web editor and upload limits (M11).
type Web struct {
	MaxEditBytes        string `mapstructure:"max_edit_bytes"`
	MaxUploadBytes      string `mapstructure:"max_upload_bytes"`
	MaxUploadTotalBytes string `mapstructure:"max_upload_total_bytes"`
}

// Database selects SQLite or Postgres.
type Database struct {
	URL     string `mapstructure:"url"`
	MaxOpen int    `mapstructure:"max_open"`
}

// Storage selects the blob store.
type Storage struct {
	Kind string `mapstructure:"kind"`
	Path string `mapstructure:"path"`
	S3   S3     `mapstructure:"s3"`
}

// S3 holds S3 blob store settings.
type S3 struct {
	Endpoint  string `mapstructure:"endpoint"`
	Bucket    string `mapstructure:"bucket"`
	Region    string `mapstructure:"region"`
	AccessKey string `mapstructure:"access_key"`
	SecretKey string `mapstructure:"secret_key"`
	PathStyle bool   `mapstructure:"path_style"`
	// Prefix is prepended to every object key (several instances can share a bucket).
	Prefix string `mapstructure:"prefix"`
	// RedirectDownloads answers artifact downloads with a 302 to a presigned URL instead of proxying.
	RedirectDownloads bool `mapstructure:"redirect_downloads"`
}

// Auth holds registration and session settings.
type Auth struct {
	Registration string `mapstructure:"registration"`
	SessionTTL   string `mapstructure:"session_ttl"`
	PasswordMin  int    `mapstructure:"password_min"`
}

// GCIntervalDuration is git.gc_interval (zero when unset or invalid, which disables the schedule).
func (g Git) GCIntervalDuration() time.Duration {
	d, _ := time.ParseDuration(g.GCInterval)
	return d
}

// PruneGraceDuration is git.prune_grace, defaulting to 24h.
func (g Git) PruneGraceDuration() time.Duration {
	if d, err := time.ParseDuration(g.PruneGrace); err == nil && d > 0 {
		return d
	}
	return 24 * time.Hour
}

// SessionDuration is the parsed session_ttl.
func (a Auth) SessionDuration() time.Duration {
	d, _ := time.ParseDuration(a.SessionTTL)
	return d
}

// Runner holds Runner settings (used from M13).
type Runner struct {
	Embedded EmbeddedRunner `mapstructure:"embedded"`
	// RegistrationTTL is how long a standalone Runner registration token stays valid.
	RegistrationTTL string `mapstructure:"registration_ttl"`
}

// EmbeddedRunner configures the in-process Runner.
type EmbeddedRunner struct {
	Enabled     bool     `mapstructure:"enabled"`
	Concurrency int      `mapstructure:"concurrency"`
	Executor    string   `mapstructure:"executor"`
	DockerHost  string   `mapstructure:"docker_host"`
	AllowShell  bool     `mapstructure:"allow_shell"`
	Labels      []string `mapstructure:"labels"`
	// CPUs and Memory are the default per-Job limits; MaxCPUs and MaxMemory (optional) clamp what a Job may request.
	CPUs      float64 `mapstructure:"cpus"`
	Memory    string  `mapstructure:"memory"`
	MaxCPUs   float64 `mapstructure:"max_cpus"`
	MaxMemory string  `mapstructure:"max_memory"`
	// ServiceMemory caps each service container (M14).
	ServiceMemory string `mapstructure:"service_memory"`
}

// Events holds the event stream settings (M16).
type Events struct {
	Retention       string `mapstructure:"retention"`
	MaxPerPrincipal int    `mapstructure:"max_per_principal"`
}

// Webhooks holds Webhook delivery settings (M16). AllowPrivate is config-file only.
type Webhooks struct {
	AllowPrivate      bool   `mapstructure:"allow_private"`
	MaxConcurrency    int    `mapstructure:"max_concurrency"`
	DeliveryRetention string `mapstructure:"delivery_retention"`
}

// Migrations holds migration settings (M18). AllowPrivate is config-file only and also lifts the
// private-address refusal for Mirrors.
type Migrations struct {
	Enabled       bool   `mapstructure:"enabled"`
	MaxConcurrent int    `mapstructure:"max_concurrent"`
	MaxPerUser    int    `mapstructure:"max_per_user"`
	MaxDuration   string `mapstructure:"max_duration"`
	AllowPrivate  bool   `mapstructure:"allow_private"`
}

// Mirrors holds Mirror settings (M18).
type Mirrors struct {
	MaxConcurrent int    `mapstructure:"max_concurrent"`
	MaxFetchSize  string `mapstructure:"max_fetch_size"`
	MinInterval   string `mapstructure:"min_interval"`
}

// Notifications holds inbox settings (M16).
type Notifications struct {
	DoneRetention string `mapstructure:"done_retention"`
}

// Pipelines holds Pipeline defaults (used from M12).
type Pipelines struct {
	DefaultImage      string `mapstructure:"default_image"`
	JobTimeout        string `mapstructure:"job_timeout"`
	LogRetention      string `mapstructure:"log_retention"`
	ArtifactRetention string `mapstructure:"artifact_retention"`
	// Artifact and cache limits (M14): per-entry caps, per-Repository quotas, retention.
	MaxArtifactBytes string `mapstructure:"max_artifact_bytes"`
	ArtifactQuota    string `mapstructure:"artifact_quota"`
	MaxCacheBytes    string `mapstructure:"max_cache_bytes"`
	CacheQuota       string `mapstructure:"cache_quota"`
	CacheRetention   string `mapstructure:"cache_retention"`
	// ServiceWait is how long a Job waits for each service to become ready.
	ServiceWait string `mapstructure:"service_wait"`
	// MaxHookBody caps the body of an inbound webhook trigger.
	MaxHookBody string `mapstructure:"max_hook_body"`
	MaxLogBytes string `mapstructure:"max_log_bytes"`
	// MaxFileBytes is the size limit of one Pipeline file.
	MaxFileBytes string `mapstructure:"max_file_bytes"`
	// MaxQueuedRuns caps non-completed Runs per Repository; MaxRefsPerPush caps refs that trigger Runs per push.
	MaxQueuedRuns  int `mapstructure:"max_queued_runs"`
	MaxRefsPerPush int `mapstructure:"max_refs_per_push"`
}

// Releases holds Release limits (M17).
type Releases struct {
	// MaxAssetSize caps one uploaded asset; MaxAssetsPerRelease caps assets per Release.
	MaxAssetSize        string `mapstructure:"max_asset_size"`
	MaxAssetsPerRelease int    `mapstructure:"max_assets_per_release"`
}

// Archives holds source archive limits (M17).
type Archives struct {
	MaxSize        string `mapstructure:"max_size"`
	MaxConcurrent  int    `mapstructure:"max_concurrent"`
	CacheRetention string `mapstructure:"cache_retention"`
}

// Agents holds the agent feature switch and defaults (used from M20).
type Agents struct {
	Enabled            bool   `mapstructure:"enabled"`
	DefaultTier        string `mapstructure:"default_tier"`
	DefaultLeaseTTL    string `mapstructure:"default_lease_ttl"`
	MaxLeaseTTL        string `mapstructure:"max_lease_ttl"`
	TrajectoryMaxBytes string `mapstructure:"trajectory_max_bytes"`
	// RequireGeneratedByTrailer refuses Agent pushes whose commits lack a matching Generated-by trailer (SPEC §10.3).
	RequireGeneratedByTrailer bool `mapstructure:"require_generated_by_trailer"`
}

// Trajectories holds Trajectory viewer settings (M23, SPEC §14.7).
type Trajectories struct {
	// ShowThoughts serves `thought` steps; when false they are dropped at read time.
	ShowThoughts bool `mapstructure:"show_thoughts"`
}

// Leases holds Lease enforcement settings (M22).
type Leases struct {
	// EnforceOnUsers refuses (instead of warning about) User pushes that touch a Lease held by another Principal.
	EnforceOnUsers bool `mapstructure:"enforce_on_users"`
}

// MCP holds MCP settings (used from M19).
type MCP struct {
	Enabled            bool     `mapstructure:"enabled"`
	Path               string   `mapstructure:"path"`
	ReadOnly           bool     `mapstructure:"read_only"`
	Toolsets           []string `mapstructure:"toolsets"`
	MaxSessions        int      `mapstructure:"max_sessions"`
	SessionIdleTimeout string   `mapstructure:"session_idle_timeout"`
	CallTimeout        string   `mapstructure:"call_timeout"`
	MaxOutputBytes     int      `mapstructure:"max_output_bytes"`
	RateLimitPerMinute int      `mapstructure:"rate_limit_per_minute"`
	AllowedOrigins     []string `mapstructure:"allowed_origins"`
}

// Metrics holds /metrics settings (used from M24).
type Metrics struct {
	Enabled bool   `mapstructure:"enabled"`
	Token   string `mapstructure:"token"`
}

// Log holds logging settings.
type Log struct {
	Level   string `mapstructure:"level"`
	Format  string `mapstructure:"format"`
	Verbose bool   `mapstructure:"verbose"`
}

// flagKeys maps long flag names to config keys.
var flagKeys = map[string]string{
	"listen":     "server.listen",
	"url":        "server.url",
	"ssh-listen": "ssh.listen",
	"data-dir":   "server.data_dir",
	"database":   "database.url",
	"log-level":  "log.level",
	"log-format": "log.format",
	"verbose":    "log.verbose",

	"banner-style": "server.banner",
}

// defaults is the full reference key set with its default values.
var defaults = map[string]any{
	"http.max_sse":                        200,
	"server.url":                          "http://localhost:7420",
	"server.listen":                       "127.0.0.1:7420",
	"server.data_dir":                     "~/.local/share/clawhammer",
	"server.trusted_proxies":              []string{},
	"server.tls_cert":                     "",
	"server.tls_key":                      "",
	"server.banner":                       "compact",
	"ssh.enabled":                         true,
	"ssh.listen":                          "127.0.0.1:2222",
	"ssh.host_key":                        "",
	"ssh.clone_host":                      "",
	"git.max_push_size":                   "1GiB",
	"git.max_objects":                     5000000,
	"git.max_object_size":                 "512MiB",
	"git.max_delta_depth":                 50,
	"git.gc_interval":                     "24h",
	"git.prune_grace":                     "336h",
	"repo.retention_days":                 7,
	"web.max_edit_bytes":                  "1MiB",
	"web.max_upload_bytes":                "50MiB",
	"web.max_upload_total_bytes":          "100MiB",
	"database.url":                        "",
	"database.max_open":                   8,
	"storage.kind":                        "fs",
	"storage.path":                        "",
	"storage.s3.endpoint":                 "",
	"storage.s3.bucket":                   "",
	"storage.s3.region":                   "auto",
	"storage.s3.access_key":               "",
	"storage.s3.secret_key":               "",
	"storage.s3.path_style":               true,
	"storage.s3.prefix":                   "",
	"storage.s3.redirect_downloads":       false,
	"auth.registration":                   "invite",
	"auth.session_ttl":                    "720h",
	"auth.password_min":                   10,
	"runner.registration_ttl":             "24h",
	"runner.embedded.enabled":             true,
	"runner.embedded.concurrency":         1,
	"runner.embedded.executor":            "docker",
	"runner.embedded.docker_host":         "",
	"runner.embedded.allow_shell":         false,
	"runner.embedded.labels":              []string{"linux", "embedded"},
	"runner.embedded.cpus":                1.0,
	"runner.embedded.memory":              "768MiB",
	"runner.embedded.max_cpus":            0.0,
	"runner.embedded.max_memory":          "",
	"runner.embedded.service_memory":      "512MiB",
	"pipelines.service_wait":              "120s",
	"pipelines.max_hook_body":             "1MiB",
	"pipelines.default_image":             "alpine:3.20",
	"pipelines.job_timeout":               "60m",
	"pipelines.log_retention":             "30d",
	"events.retention":                    "7d",
	"events.max_per_principal":            10,
	"webhooks.allow_private":              false,
	"webhooks.max_concurrency":            4,
	"webhooks.delivery_retention":         "30d",
	"notifications.done_retention":        "90d",
	"migrations.enabled":                  true,
	"migrations.max_concurrent":           1,
	"migrations.max_per_user":             3,
	"migrations.max_duration":             "24h",
	"migrations.allow_private":            false,
	"mirrors.max_concurrent":              2,
	"mirrors.max_fetch_size":              "2GiB",
	"mirrors.min_interval":                "600s",
	"pipelines.artifact_retention":        "14d",
	"pipelines.max_artifact_bytes":        "1GiB",
	"pipelines.artifact_quota":            "2GiB",
	"releases.max_asset_size":             "2GiB",
	"releases.max_assets_per_release":     100,
	"archives.max_size":                   "1GiB",
	"archives.max_concurrent":             2,
	"archives.cache_retention":            "30d",
	"pipelines.max_cache_bytes":           "1GiB",
	"pipelines.cache_quota":               "2GiB",
	"pipelines.cache_retention":           "7d",
	"pipelines.max_log_bytes":             "64MiB",
	"pipelines.max_file_bytes":            "256KiB",
	"pipelines.max_queued_runs":           100,
	"pipelines.max_refs_per_push":         3,
	"agents.enabled":                      false,
	"agents.default_tier":                 "suggest",
	"agents.default_lease_ttl":            "30m",
	"agents.max_lease_ttl":                "4h",
	"leases.enforce_on_users":             false,
	"trajectories.show_thoughts":          true,
	"agents.trajectory_max_bytes":         "8MiB",
	"agents.require_generated_by_trailer": true,
	"mcp.enabled":                         true,
	"mcp.path":                            "/mcp",
	"mcp.read_only":                       false,
	"mcp.toolsets":                        []string{},
	"mcp.max_sessions":                    200,
	"mcp.session_idle_timeout":            "30m",
	"mcp.call_timeout":                    "60s",
	"mcp.max_output_bytes":                65536,
	"mcp.rate_limit_per_minute":           300,
	"mcp.allowed_origins":                 []string{},
	"metrics.enabled":                     true,
	"metrics.token":                       "",
	"log.level":                           "info",
	"log.format":                          "text",
	"log.verbose":                         false,
}

// ExpandHome expands a leading "~/" to the user's home directory.
func ExpandHome(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		if h, err := os.UserHomeDir(); err == nil {
			return filepath.Join(h, strings.TrimPrefix(p, "~"))
		}
	}
	return p
}

// DefaultDataDir returns the default data directory: $XDG_DATA_HOME/clawhammer
// when XDG_DATA_HOME is set to an absolute path (per the XDG spec, relative
// values are ignored), otherwise ~/.local/share/clawhammer.
func DefaultDataDir() string {
	if x := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(x) {
		return filepath.Join(x, "clawhammer")
	}
	return "~/.local/share/clawhammer"
}

// ConfigSearchHelp describes the config file search order for CLI help text.
const ConfigSearchHelp = "default: the first of ./clawhammer.toml, " +
	"$XDG_CONFIG_HOME/clawhammer/clawhammer.toml (~/.config/clawhammer/clawhammer.toml when unset), " +
	"/etc/clawhammer/clawhammer.toml that exists; the data directory is never searched"

// DataDirHelp describes the data directory default for CLI help text.
func DataDirHelp() string {
	return "Data directory (default: " + DefaultDataDir() + "; $XDG_DATA_HOME/clawhammer when XDG_DATA_HOME is an absolute path, else ~/.local/share/clawhammer)"
}

// ConfigDir returns the per-user config directory for clawhammer:
// $XDG_CONFIG_HOME/clawhammer when XDG_CONFIG_HOME is an absolute path,
// otherwise ~/.config/clawhammer. Empty when the home directory is unknown.
func ConfigDir() string {
	if x := os.Getenv("XDG_CONFIG_HOME"); filepath.IsAbs(x) {
		return filepath.Join(x, "clawhammer")
	}
	if h, err := os.UserHomeDir(); err == nil {
		return filepath.Join(h, ".config", "clawhammer")
	}
	return ""
}

// SystemConfigDir is where packages ship the system-wide config file.
const SystemConfigDir = "/etc/clawhammer"

// FindConfigFile implements the SPEC §4.1 search order when --config is not
// given: ./clawhammer.toml, $XDG_CONFIG_HOME/clawhammer/clawhammer.toml,
// /etc/clawhammer/clawhammer.toml (each also as .yaml/.yml). The first file
// found wins; it returns "" when there is none.
func FindConfigFile() string {
	dirs := []string{"."}
	if d := ConfigDir(); d != "" {
		dirs = append(dirs, d)
	}
	dirs = append(dirs, SystemConfigDir)
	for _, d := range dirs {
		for _, ext := range []string{"toml", "yaml", "yml"} {
			p := filepath.Join(d, "clawhammer."+ext)
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p
			}
		}
	}
	return ""
}

// Load builds the effective configuration. file may be empty; flags may be nil.
func Load(file string, flags *pflag.FlagSet) (*Config, error) {
	v := viper.New()
	for k, d := range defaults {
		v.SetDefault(k, d)
	}
	v.SetDefault("server.data_dir", DefaultDataDir())
	v.SetEnvPrefix("CLAWHAMMER")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "__"))
	v.AutomaticEnv()

	if flags != nil {
		for long, key := range flagKeys {
			if f := flags.Lookup(long); f != nil && f.Changed {
				if err := v.BindPFlag(key, f); err != nil {
					return nil, err
				}
			}
		}
	}

	// The config file is found without consulting the data directory, so
	// server.data_dir can be set in it (SPEC §4.1).
	if file == "" {
		file = FindConfigFile()
	}
	if file != "" {
		v.SetConfigFile(file)
		if err := v.ReadInConfig(); err != nil {
			return nil, fmt.Errorf("read config: %w", err)
		}
	}
	for _, k := range v.AllKeys() {
		if _, ok := defaults[k]; !ok {
			return nil, fmt.Errorf("unknown config key %q", k)
		}
	}

	var c Config
	if err := v.Unmarshal(&c); err != nil {
		return nil, err
	}
	c.File = file
	if flags != nil {
		if f := flags.Lookup("no-migrate"); f != nil {
			c.NoMigrate = f.Value.String() == "true"
		}
		if f := flags.Lookup("no-banner"); f != nil && f.Value.String() == "true" {
			c.Server.Banner = "off" // the flag wins over env and file
		}
	}
	if c.Log.Verbose {
		c.Log.Level = "debug"
	}
	c.Server.DataDir = absPath(ExpandHome(c.Server.DataDir))
	if c.Database.URL == "" {
		c.Database.URL = "sqlite://" + filepath.Join(c.Server.DataDir, "clawhammer.db")
	}
	if c.Storage.Path == "" {
		c.Storage.Path = filepath.Join(c.Server.DataDir, "blobs")
	}
	return &c, c.validate()
}

func absPath(p string) string {
	if a, err := filepath.Abs(p); err == nil {
		return a
	}
	return p
}

func (c *Config) validate() error {
	oneOf := func(name, val string, allowed ...string) error {
		for _, a := range allowed {
			if val == a {
				return nil
			}
		}
		return fmt.Errorf("invalid %s %q (want one of %s)", name, val, strings.Join(allowed, ", "))
	}
	for _, e := range []error{
		oneOf("log.level", c.Log.Level, "debug", "info", "warn", "error"),
		oneOf("log.format", c.Log.Format, "text", "json"),
		oneOf("server.banner", c.Server.Banner, "compact", "full", "off"),
		oneOf("auth.registration", c.Auth.Registration, "open", "invite", "closed"),
		oneOf("storage.kind", c.Storage.Kind, "fs", "s3"),
		oneOf("runner.embedded.executor", c.Runner.Embedded.Executor, "docker", "shell"),
		oneOf("agents.default_tier", c.Agents.DefaultTier, "suggest", "act"),
	} {
		if e != nil {
			return e
		}
	}
	for _, kv := range [][2]string{{"mcp.session_idle_timeout", c.MCP.SessionIdleTimeout}, {"mcp.call_timeout", c.MCP.CallTimeout}} {
		if d, err := time.ParseDuration(kv[1]); err != nil || d <= 0 {
			return fmt.Errorf("invalid %s %q (want a positive duration such as 30m)", kv[0], kv[1])
		}
	}
	if !strings.HasPrefix(c.MCP.Path, "/") || c.MCP.MaxSessions < 1 || c.MCP.MaxOutputBytes < 1024 || c.MCP.RateLimitPerMinute < 1 {
		return fmt.Errorf("invalid mcp settings: path must start with /, max_sessions >= 1, max_output_bytes >= 1024, rate_limit_per_minute >= 1")
	}
	if c.Storage.Kind == "s3" {
		s := c.Storage.S3
		for _, kv := range [][2]string{{"storage.s3.endpoint", s.Endpoint}, {"storage.s3.bucket", s.Bucket}, {"storage.s3.access_key", s.AccessKey}, {"storage.s3.secret_key", s.SecretKey}} {
			if kv[1] == "" {
				return fmt.Errorf("%s is required when storage.kind = \"s3\"", kv[0])
			}
		}
	}
	if c.Storage.Kind == "s3" {
		if u, err := url.Parse(c.Storage.S3.Endpoint); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return fmt.Errorf("storage.s3.endpoint %q must be an http(s) URL", c.Storage.S3.Endpoint)
		}
	}
	for _, kv := range [][2]string{{"releases.max_asset_size", c.Releases.MaxAssetSize}, {"archives.max_size", c.Archives.MaxSize}} {
		if n, err := ParseSize(kv[1]); err != nil || n < 1 {
			return fmt.Errorf("invalid %s %q", kv[0], kv[1])
		}
	}
	if c.Releases.MaxAssetsPerRelease < 1 || c.Archives.MaxConcurrent < 1 {
		return errors.New("releases.max_assets_per_release and archives.max_concurrent must be at least 1")
	}
	if c.Auth.PasswordMin < 8 {
		return errors.New("auth.password_min must be at least 8")
	}
	if c.Repo.RetentionDays < 1 {
		return errors.New("repo.retention_days must be at least 1")
	}
	if c.Database.MaxOpen < 1 {
		return errors.New("database.max_open must be at least 1")
	}
	for name, val := range map[string]string{
		"auth.session_ttl": c.Auth.SessionTTL, "git.gc_interval": c.Git.GCInterval, "git.prune_grace": c.Git.PruneGrace,
		"pipelines.job_timeout": c.Pipelines.JobTimeout, "agents.default_lease_ttl": c.Agents.DefaultLeaseTTL,
		"agents.max_lease_ttl": c.Agents.MaxLeaseTTL,
	} {
		if d, err := time.ParseDuration(val); err != nil || d <= 0 {
			return fmt.Errorf("invalid duration for %s: %q", name, val)
		}
	}
	for name, val := range map[string]string{
		"git.max_push_size": c.Git.MaxPushSize, "git.max_object_size": c.Git.MaxObjectSize,
		"web.max_edit_bytes": c.Web.MaxEditBytes, "web.max_upload_bytes": c.Web.MaxUploadBytes, "web.max_upload_total_bytes": c.Web.MaxUploadTotalBytes,
		"runner.embedded.memory": c.Runner.Embedded.Memory, "pipelines.max_log_bytes": c.Pipelines.MaxLogBytes, "pipelines.max_file_bytes": c.Pipelines.MaxFileBytes, "agents.trajectory_max_bytes": c.Agents.TrajectoryMaxBytes,
	} {
		if _, err := ParseSize(val); err != nil {
			return fmt.Errorf("invalid size for %s: %w", name, err)
		}
	}
	if c.Runner.Embedded.MaxMemory != "" {
		if _, err := ParseSize(c.Runner.Embedded.MaxMemory); err != nil {
			return fmt.Errorf("invalid size for runner.embedded.max_memory: %w", err)
		}
	}
	if c.Runner.Embedded.CPUs < 0 || c.Runner.Embedded.MaxCPUs < 0 {
		return fmt.Errorf("runner.embedded.cpus and max_cpus must not be negative")
	}
	return nil
}

// ParseSize parses sizes such as "512MiB", "1GiB", "64KB" or "100" (bytes).
func ParseSize(s string) (int64, error) {
	s = strings.TrimSpace(s)
	units := []struct {
		suffix string
		mult   int64
	}{{"KiB", 1 << 10}, {"MiB", 1 << 20}, {"GiB", 1 << 30}, {"TiB", 1 << 40}, {"KB", 1000}, {"MB", 1000 * 1000}, {"GB", 1000 * 1000 * 1000}, {"B", 1}}
	mult := int64(1)
	for _, u := range units {
		if strings.HasSuffix(s, u.suffix) {
			s, mult = strings.TrimSpace(strings.TrimSuffix(s, u.suffix)), u.mult
			break
		}
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("cannot parse size %q", s)
	}
	return n * mult, nil
}
