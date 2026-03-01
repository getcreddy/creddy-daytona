package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	sdk "github.com/getcreddy/creddy-plugin-sdk"
)

const (
	PluginName            = "daytona"
	defaultDaytonaBaseURL = "https://api.daytona.io"
)

var PluginVersion = "dev"

type DaytonaPlugin struct {
	config *DaytonaConfig
}

type DaytonaConfig struct {
	APIKey         string `json:"api_key"`
	BaseURL        string `json:"base_url"`
	OrganizationID string `json:"organization_id"`
}

func NewPlugin() *DaytonaPlugin {
	return &DaytonaPlugin{}
}

func (p *DaytonaPlugin) Info(ctx context.Context) (*sdk.PluginInfo, error) {
	return &sdk.PluginInfo{
		Name:             PluginName,
		Version:          PluginVersion,
		Description:      "Ephemeral Daytona API keys for sandbox management",
		MinCreddyVersion: "0.4.0",
	}, nil
}

func (p *DaytonaPlugin) ConfigSchema(ctx context.Context) ([]sdk.ConfigField, error) {
	return []sdk.ConfigField{
		{
			Name:        "api_key",
			Type:        "secret",
			Description: "Daytona API key (from dashboard)",
			Required:    true,
		},
		{
			Name:        "base_url",
			Type:        "string",
			Description: "Daytona API base URL",
			Required:    false,
			Default:     defaultDaytonaBaseURL,
		},
		{
			Name:        "organization_id",
			Type:        "string",
			Description: "Default organization ID (optional)",
			Required:    false,
		},
	}, nil
}

func (p *DaytonaPlugin) Configure(ctx context.Context, configJSON string) error {
	var config DaytonaConfig
	if err := json.Unmarshal([]byte(configJSON), &config); err != nil {
		return fmt.Errorf("invalid config JSON: %w", err)
	}

	if config.APIKey == "" {
		return fmt.Errorf("api_key is required")
	}
	if config.BaseURL == "" {
		config.BaseURL = defaultDaytonaBaseURL
	}

	p.config = &config
	return nil
}

func (p *DaytonaPlugin) Validate(ctx context.Context) error {
	if p.config == nil {
		return fmt.Errorf("not configured")
	}

	// Verify API key works by fetching current key details
	req, err := http.NewRequestWithContext(ctx, "GET",
		fmt.Sprintf("%s/api-keys/current", p.config.BaseURL), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+p.config.APIKey)
	if p.config.OrganizationID != "" {
		req.Header.Set("X-Daytona-Organization-ID", p.config.OrganizationID)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to connect to Daytona API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return fmt.Errorf("invalid API key")
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error (%d): %s", resp.StatusCode, string(body))
	}

	return nil
}

func (p *DaytonaPlugin) Scopes(ctx context.Context) ([]sdk.ScopeSpec, error) {
	return []sdk.ScopeSpec{
		{
			Pattern:     "daytona",
			Description: "Full Daytona API access",
			Examples:    []string{"daytona"},
		},
		{
			Pattern:     "daytona:workspaces",
			Description: "Create and manage workspaces",
			Examples:    []string{"daytona:workspaces"},
		},
		{
			Pattern:     "daytona:workspaces:read",
			Description: "List and view workspaces only",
			Examples:    []string{"daytona:workspaces:read"},
		},
		{
			Pattern:     "daytona:org:*",
			Description: "Access scoped to specific organization",
			Examples:    []string{"daytona:org:myorg"},
		},
	}, nil
}

func (p *DaytonaPlugin) MatchScope(ctx context.Context, scope string) (bool, error) {
	if scope == "daytona" {
		return true, nil
	}
	if strings.HasPrefix(scope, "daytona:") {
		return true, nil
	}
	return false, nil
}

func (p *DaytonaPlugin) Constraints(ctx context.Context) (*sdk.Constraints, error) {
	return &sdk.Constraints{
		MinTTL: 1 * time.Minute,
		MaxTTL: 24 * time.Hour,
	}, nil
}

func (p *DaytonaPlugin) GetCredential(ctx context.Context, req *sdk.CredentialRequest) (*sdk.Credential, error) {
	if p.config == nil {
		return nil, fmt.Errorf("not configured")
	}

	// Determine organization ID from scope or config
	orgID := p.config.OrganizationID
	if strings.HasPrefix(req.Scope, "daytona:org:") {
		orgID = strings.TrimPrefix(req.Scope, "daytona:org:")
	}

	// Generate a unique name for the API key
	keyName := fmt.Sprintf("creddy-%s-%d", req.Agent.Name, time.Now().UnixNano())

	// Create API key via Daytona API
	apiKey, keyID, err := p.createAPIKey(ctx, keyName, orgID)
	if err != nil {
		return nil, fmt.Errorf("failed to create API key: %w", err)
	}

	expiresAt := time.Now().Add(req.TTL)

	return &sdk.Credential{
		Value:      apiKey,
		ExternalID: keyID,
		ExpiresAt:  expiresAt,
		Metadata: map[string]string{
			"key_name":        keyName,
			"organization_id": orgID,
			"base_url":        p.config.BaseURL,
		},
	}, nil
}

func (p *DaytonaPlugin) RevokeCredential(ctx context.Context, externalID string) error {
	if p.config == nil {
		return nil
	}

	// Delete the API key
	req, err := http.NewRequestWithContext(ctx, "DELETE",
		fmt.Sprintf("%s/api-keys/%s", p.config.BaseURL, externalID), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+p.config.APIKey)
	if p.config.OrganizationID != "" {
		req.Header.Set("X-Daytona-Organization-ID", p.config.OrganizationID)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// 404 is fine - key already deleted
	if resp.StatusCode == http.StatusNotFound {
		return nil
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to revoke key: %s", string(body))
	}

	return nil
}

// createAPIKey creates a new API key via Daytona API
func (p *DaytonaPlugin) createAPIKey(ctx context.Context, name string, orgID string) (string, string, error) {
	payload := map[string]interface{}{
		"name": name,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", "", err
	}

	req, err := http.NewRequestWithContext(ctx, "POST",
		fmt.Sprintf("%s/api-keys", p.config.BaseURL),
		bytes.NewReader(body))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Authorization", "Bearer "+p.config.APIKey)
	req.Header.Set("Content-Type", "application/json")
	if orgID != "" {
		req.Header.Set("X-Daytona-Organization-ID", orgID)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return "", "", fmt.Errorf("API error (%d): %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Key   string `json:"key"`
		Token string `json:"token"` // Some APIs return token instead of key
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", "", fmt.Errorf("failed to parse response: %w", err)
	}

	// Handle both key and token field names
	apiKey := result.Key
	if apiKey == "" {
		apiKey = result.Token
	}

	// Use name as ID if no ID returned
	keyID := result.ID
	if keyID == "" {
		keyID = result.Name
	}

	return apiKey, keyID, nil
}
