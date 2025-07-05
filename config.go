package main

import (
	"fmt"
	"time"
)

type Config struct {
	OAuth2 OAuth2Config `toml:"oauth2"`
	Jobs   []Job        `toml:"jobs"`
}

type OAuth2Config struct {
	ClientID     string   `toml:"client_id"`
	ClientSecret string   `toml:"client_secret"`
	TokenURL     string   `toml:"token_url"`
	Scopes       []string `toml:"scopes"`
}

type Job struct {
	Name     string            `toml:"name"`
	Schedule string            `toml:"schedule"`
	URL      string            `toml:"url"`
	Method   string            `toml:"method"`
	Headers  map[string]string `toml:"headers"`
	Body     string            `toml:"body"`
	Timeout  time.Duration     `toml:"timeout"`
}

func (c *Config) Validate() error {
	if c.OAuth2.ClientID == "" {
		return fmt.Errorf("oauth2.client_id is required")
	}
	if c.OAuth2.ClientSecret == "" {
		return fmt.Errorf("oauth2.client_secret is required")
	}
	if c.OAuth2.TokenURL == "" {
		return fmt.Errorf("oauth2.token_url is required")
	}

	for i, job := range c.Jobs {
		if job.Name == "" {
			return fmt.Errorf("job[%d].name is required", i)
		}
		if job.Schedule == "" {
			return fmt.Errorf("job[%d].schedule is required", i)
		}
		if job.URL == "" {
			return fmt.Errorf("job[%d].url is required", i)
		}
		if job.Method == "" {
			c.Jobs[i].Method = "GET"
		}
		// If timeout is 0, leave it as 0 to indicate no timeout
	}

	return nil
}
