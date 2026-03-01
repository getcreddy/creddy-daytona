//go:build integration

package main

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	sdk "github.com/getcreddy/creddy-plugin-sdk"
)

func getTestConfig(t *testing.T) string {
	apiKey := os.Getenv("DAYTONA_API_KEY")
	if apiKey == "" {
		t.Skip("DAYTONA_API_KEY not set, skipping integration tests")
	}

	baseURL := os.Getenv("DAYTONA_BASE_URL")
	if baseURL == "" {
		baseURL = defaultDaytonaBaseURL
	}

	orgID := os.Getenv("DAYTONA_ORGANIZATION_ID")

	return fmt.Sprintf(`{
		"api_key": "%s",
		"base_url": "%s",
		"organization_id": "%s"
	}`, apiKey, baseURL, orgID)
}

func TestIntegration_PluginInfo(t *testing.T) {
	plugin := NewPlugin()
	info, err := plugin.Info(context.Background())
	if err != nil {
		t.Fatalf("Info() error: %v", err)
	}

	if info.Name != "daytona" {
		t.Errorf("expected name 'daytona', got %q", info.Name)
	}
	t.Logf("Plugin: %s v%s", info.Name, info.Version)
}

func TestIntegration_Configure(t *testing.T) {
	config := getTestConfig(t)
	plugin := NewPlugin()
	
	err := plugin.Configure(context.Background(), config)
	if err != nil {
		t.Fatalf("Configure() error: %v", err)
	}
}

func TestIntegration_Validate(t *testing.T) {
	config := getTestConfig(t)
	plugin := NewPlugin()
	
	err := plugin.Configure(context.Background(), config)
	if err != nil {
		t.Fatalf("Configure() error: %v", err)
	}

	err = plugin.Validate(context.Background())
	if err != nil {
		t.Fatalf("Validate() error: %v", err)
	}
	t.Log("API key validated ✓")
}

func TestIntegration_FullLifecycle(t *testing.T) {
	config := getTestConfig(t)
	plugin := NewPlugin()
	
	err := plugin.Configure(context.Background(), config)
	if err != nil {
		t.Fatalf("Configure() error: %v", err)
	}

	err = plugin.Validate(context.Background())
	if err != nil {
		t.Fatalf("Validate() error: %v", err)
	}

	// Create an API key
	cred, err := plugin.GetCredential(context.Background(), &sdk.CredentialRequest{
		Scope: "daytona",
		TTL:   5 * time.Minute,
		Agent: sdk.Agent{
			ID:   "integration-test",
			Name: "integration-test",
		},
	})
	if err != nil {
		t.Fatalf("GetCredential() error: %v", err)
	}

	// Validate credential fields
	if cred.Value == "" {
		t.Fatal("expected credential value (API key)")
	}
	if cred.ExternalID == "" {
		t.Fatal("expected external ID (key ID/name)")
	}
	if cred.ExpiresAt.IsZero() {
		t.Fatal("expected expiration time")
	}

	t.Logf("Created API key: %s... (expires: %v)", cred.Value[:min(20, len(cred.Value))], cred.ExpiresAt)

	// Revoke the key
	err = plugin.RevokeCredential(context.Background(), cred.ExternalID)
	if err != nil {
		t.Fatalf("RevokeCredential() error: %v", err)
	}
	t.Log("Revoked API key ✓")

	// Revoking again should be idempotent
	err = plugin.RevokeCredential(context.Background(), cred.ExternalID)
	if err != nil {
		t.Fatalf("Second revoke should be idempotent: %v", err)
	}
	t.Log("Second revoke idempotent ✓")
}

func TestIntegration_InvalidAPIKey(t *testing.T) {
	plugin := NewPlugin()
	
	config := `{
		"api_key": "invalid-key-12345",
		"base_url": "https://api.daytona.io"
	}`
	
	err := plugin.Configure(context.Background(), config)
	if err != nil {
		t.Fatalf("Configure() error: %v", err)
	}

	err = plugin.Validate(context.Background())
	if err == nil {
		t.Fatal("expected error for invalid API key")
	}
	t.Logf("Invalid API key correctly rejected: %v", err)
}
