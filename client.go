package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"golang.org/x/oauth2/clientcredentials"
)

type HTTPClient struct {
	client *http.Client
	config *clientcredentials.Config
	logger *slog.Logger
}

func NewHTTPClient(oauth2Config OAuth2Config, logger *slog.Logger) *HTTPClient {
	config := &clientcredentials.Config{
		ClientID:     oauth2Config.ClientID,
		ClientSecret: oauth2Config.ClientSecret,
		TokenURL:     oauth2Config.TokenURL,
		Scopes:       oauth2Config.Scopes,
	}

	return &HTTPClient{
		client: &http.Client{
			Timeout: 60 * time.Second,
		},
		config: config,
		logger: logger,
	}
}

func (c *HTTPClient) Execute(job Job) error {
	var ctx context.Context
	var cancel context.CancelFunc

	if job.Timeout == 0 {
		// No timeout configured - use background context without timeout
		ctx, cancel = context.WithCancel(context.Background())
	} else {
		// Use configured timeout
		ctx, cancel = context.WithTimeout(context.Background(), job.Timeout)
	}
	defer cancel()

	// Get OAuth2 token
	token, err := c.config.Token(ctx)
	if err != nil {
		c.logger.Error("Failed to get OAuth2 token", "error", err.Error())
		return fmt.Errorf("failed to get OAuth2 token: %w", err)
	}

	c.logger.Debug("OAuth2 token obtained", "token_type", token.TokenType)

	// Create request
	var body io.Reader
	if job.Body != "" {
		body = bytes.NewBufferString(job.Body)
	}

	req, err := http.NewRequestWithContext(ctx, job.Method, job.URL, body)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Add OAuth2 token
	token.SetAuthHeader(req)

	// Add custom headers
	for key, value := range job.Headers {
		req.Header.Set(key, value)
	}

	// Set content type if body is present and not already set
	if job.Body != "" && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}

	c.logger.Debug("Making HTTP request", "method", job.Method, "url", job.URL, "auth_header", req.Header.Get("Authorization")[:20]+"...")

	// Execute request
	resp, err := c.client.Do(req)
	if err != nil {
		c.logger.Error("HTTP request failed", "error", err.Error())
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read response body for logging
	bodyBytes, _ := io.ReadAll(resp.Body)
	c.logger.Debug("HTTP response received", "status", resp.StatusCode, "body", string(bodyBytes))

	// Check response status
	if resp.StatusCode >= 400 {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(bodyBytes))
	}

	return nil
}
