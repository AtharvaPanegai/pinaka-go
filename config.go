package pinaka

import (
	"errors"
	"os"
)

// Config holds SDK initialization options.
type Config struct {
	APIKey      string
	Service     string
	// RepoId from the Repositories page in your Garuda dashboard.
	// When provided, repo resolution is exact — no name matching needed.
	RepoId      string
	Environment string
	Release     string
	MaxLogLines int
	Debug       bool
	Enabled     *bool // nil means true
}

func (c *Config) validate() error {
	if c.APIKey == "" {
		return errors.New("pinaka: APIKey is required")
	}
	if c.Service == "" {
		return errors.New("pinaka: Service is required")
	}
	return nil
}

func (c *Config) withDefaults() Config {
	out := *c
	if out.Environment == "" {
		if env := os.Getenv("APP_ENV"); env != "" {
			out.Environment = env
		} else {
			out.Environment = "production"
		}
	}
	if out.Release == "" {
		out.Release = os.Getenv("APP_VERSION")
	}
	if out.MaxLogLines <= 0 {
		out.MaxLogLines = 100
	}
	if out.MaxLogLines > 1000 {
		out.MaxLogLines = 1000
	}
	if out.Enabled == nil {
		t := true
		out.Enabled = &t
	}
	return out
}

func (c *Config) isEnabled() bool {
	return c.Enabled == nil || *c.Enabled
}
