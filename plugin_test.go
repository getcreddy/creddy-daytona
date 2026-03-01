package main

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	sdk "github.com/getcreddy/creddy-plugin-sdk"
)

func TestPluginInfo(t *testing.T) {
	plugin := NewPlugin()
	info, err := plugin.Info(context.Background())
	if err != nil {
		t.Fatalf("Info() error: %v", err)
	}

	if info.Name != "daytona" {
		t.Errorf("expected name 'daytona', got %q", info.Name)
	}
	if info.Version == "" {
		t.Error("expected non-empty version")
	}
}

func TestConfigSchema(t *testing.T) {
	plugin := NewPlugin()
	schema, err := plugin.ConfigSchema(context.Background())
	if err != nil {
		t.Fatalf("ConfigSchema() error: %v", err)
	}

	if len(schema) == 0 {
		t.Fatal("expected non-empty schema")
	}

	// Check required fields
	hasAPIKey := false
	for _, field := range schema {
		if field.Name == "api_key" {
			hasAPIKey = true
			if !field.Required {
				t.Error("api_key should be required")
			}
		}
	}
	if !hasAPIKey {
		t.Error("missing api_key field")
	}
}

func TestConfigure_Valid(t *testing.T) {
	plugin := NewPlugin()
	config := `{"api_key": "daytona_xxx"}`
	err := plugin.Configure(context.Background(), config)
	if err != nil {
		t.Fatalf("Configure() error: %v", err)
	}

	if plugin.config.APIKey != "daytona_xxx" {
		t.Errorf("expected api_key 'daytona_xxx', got %q", plugin.config.APIKey)
	}
	if plugin.config.BaseURL != defaultDaytonaBaseURL {
		t.Errorf("expected default base_url, got %q", plugin.config.BaseURL)
	}
}

func TestConfigure_CustomBaseURL(t *testing.T) {
	plugin := NewPlugin()
	config := `{"api_key": "daytona_xxx", "base_url": "https://custom.daytona.io"}`
	err := plugin.Configure(context.Background(), config)
	if err != nil {
		t.Fatalf("Configure() error: %v", err)
	}

	if plugin.config.BaseURL != "https://custom.daytona.io" {
		t.Errorf("expected custom base_url, got %q", plugin.config.BaseURL)
	}
}

func TestConfigure_WithOrgID(t *testing.T) {
	plugin := NewPlugin()
	config := `{"api_key": "daytona_xxx", "organization_id": "org-123"}`
	err := plugin.Configure(context.Background(), config)
	if err != nil {
		t.Fatalf("Configure() error: %v", err)
	}

	if plugin.config.OrganizationID != "org-123" {
		t.Errorf("expected organization_id 'org-123', got %q", plugin.config.OrganizationID)
	}
}

func TestConfigure_MissingAPIKey(t *testing.T) {
	plugin := NewPlugin()
	config := `{"base_url": "https://api.daytona.io"}`
	err := plugin.Configure(context.Background(), config)
	if err == nil {
		t.Fatal("expected error for missing api_key")
	}
}

func TestConfigure_InvalidJSON(t *testing.T) {
	plugin := NewPlugin()
	err := plugin.Configure(context.Background(), `{invalid}`)
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestMatchScope(t *testing.T) {
	plugin := NewPlugin()

	tests := []struct {
		scope string
		want  bool
	}{
		{"daytona", true},
		{"daytona:workspaces", true},
		{"daytona:workspaces:read", true},
		{"daytona:org:myorg", true},
		{"github", false},
		{"tailscale", false},
	}

	for _, tt := range tests {
		t.Run(tt.scope, func(t *testing.T) {
			got, err := plugin.MatchScope(context.Background(), tt.scope)
			if err != nil {
				t.Fatalf("MatchScope() error: %v", err)
			}
			if got != tt.want {
				t.Errorf("MatchScope(%q) = %v, want %v", tt.scope, got, tt.want)
			}
		})
	}
}

func TestScopes(t *testing.T) {
	plugin := NewPlugin()
	scopes, err := plugin.Scopes(context.Background())
	if err != nil {
		t.Fatalf("Scopes() error: %v", err)
	}

	if len(scopes) == 0 {
		t.Fatal("expected at least one scope")
	}

	hasDaytona := false
	for _, s := range scopes {
		if s.Pattern == "daytona" {
			hasDaytona = true
		}
	}
	if !hasDaytona {
		t.Error("expected 'daytona' scope")
	}
}

func TestConstraints(t *testing.T) {
	plugin := NewPlugin()
	constraints, err := plugin.Constraints(context.Background())
	if err != nil {
		t.Fatalf("Constraints() error: %v", err)
	}

	if constraints.MinTTL <= 0 {
		t.Error("expected positive MinTTL")
	}
	if constraints.MaxTTL <= constraints.MinTTL {
		t.Error("expected MaxTTL > MinTTL")
	}
}

func TestValidate_NotConfigured(t *testing.T) {
	plugin := NewPlugin()
	err := plugin.Validate(context.Background())
	if err == nil {
		t.Fatal("expected error when not configured")
	}
}

func TestGetCredential_NotConfigured(t *testing.T) {
	plugin := NewPlugin()
	_, err := plugin.GetCredential(context.Background(), &sdk.CredentialRequest{
		Scope: "daytona",
		TTL:   10 * time.Minute,
	})
	if err == nil {
		t.Fatal("expected error when not configured")
	}
}

func TestRevokeCredential_NotConfigured(t *testing.T) {
	plugin := NewPlugin()
	err := plugin.RevokeCredential(context.Background(), "some-key-id")
	if err != nil {
		t.Fatalf("RevokeCredential() should not error when not configured: %v", err)
	}
}

func TestConfig_JSON(t *testing.T) {
	cfg := &DaytonaConfig{
		APIKey:         "daytona_xxx",
		BaseURL:        "https://api.daytona.io",
		OrganizationID: "org-123",
	}

	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded DaytonaConfig
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.APIKey != cfg.APIKey {
		t.Error("APIKey mismatch")
	}
	if decoded.BaseURL != cfg.BaseURL {
		t.Error("BaseURL mismatch")
	}
	if decoded.OrganizationID != cfg.OrganizationID {
		t.Error("OrganizationID mismatch")
	}
}
