// Package config loads clawhammer configuration with the precedence of
// SPEC §4.1: flags > environment (CLAWHAMMER_, "__" nesting) > file > defaults.
package config

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

// Config is the subset of the SPEC §4.2 reference config used so far.
type Config struct {
	Server   Server   `mapstructure:"server"`
	Log      Log      `mapstructure:"log"`
	DataDir  string   `mapstructure:"data_dir"`
	Database Database `mapstructure:"database"`
}

// Server holds HTTP settings.
type Server struct {
	Listen string `mapstructure:"listen"`
	URL    string `mapstructure:"url"`
	SSH    string `mapstructure:"ssh_listen"`
}

// Log holds logging settings.
type Log struct {
	Level   string `mapstructure:"level"`
	Format  string `mapstructure:"format"`
	Verbose bool   `mapstructure:"verbose"`
}

// Database is reserved for M2.
type Database struct {
	URL string `mapstructure:"url"`
}

// flagKeys maps long flag names to config keys.
var flagKeys = map[string]string{
	"listen":     "server.listen",
	"url":        "server.url",
	"ssh-listen": "server.ssh_listen",
	"data-dir":   "data_dir",
	"database":   "database.url",
	"log-level":  "log.level",
	"log-format": "log.format",
	"verbose":    "log.verbose",
}

// Load builds the effective configuration. file may be empty; flags may be nil.
func Load(file string, flags *pflag.FlagSet) (*Config, error) {
	v := viper.New()
	v.SetDefault("server.listen", "127.0.0.1:7420")
	v.SetDefault("server.url", "")
	v.SetDefault("server.ssh_listen", "")
	v.SetDefault("data_dir", "./data")
	v.SetDefault("database.url", "")
	v.SetDefault("log.level", "info")
	v.SetDefault("log.format", "text")
	v.SetDefault("log.verbose", false)

	v.SetEnvPrefix("CLAWHAMMER")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "__"))
	v.AutomaticEnv()

	if file != "" {
		v.SetConfigFile(file)
	} else {
		v.SetConfigName("clawhammer")
		v.AddConfigPath(".")
	}
	if err := v.ReadInConfig(); err != nil {
		var nf viper.ConfigFileNotFoundError
		if file != "" || !errors.As(err, &nf) {
			return nil, fmt.Errorf("read config: %w", err)
		}
	}
	if flags != nil {
		for long, key := range flagKeys {
			if f := flags.Lookup(long); f != nil && f.Changed {
				if err := v.BindPFlag(key, f); err != nil {
					return nil, err
				}
			}
		}
	}
	var c Config
	if err := v.Unmarshal(&c); err != nil {
		return nil, err
	}
	if c.Log.Verbose {
		c.Log.Level = "debug"
	}
	switch c.Log.Level {
	case "debug", "info", "warn", "error":
	default:
		return nil, fmt.Errorf("invalid log.level %q", c.Log.Level)
	}
	switch c.Log.Format {
	case "text", "json":
	default:
		return nil, fmt.Errorf("invalid log.format %q", c.Log.Format)
	}
	return &c, nil
}
