package main

import (
	"os"
	"testing"
	"time"

	"github.com/playwright-community/playwright-go"
)

func TestWebAgentCreation(t *testing.T) {
	config := AgentConfig{
		OpenAIKey:  "test-key",
		Headless:   true,
		Timeout:    30 * time.Second,
		MaxRetries: 3,
	}

	agent, err := NewWebAgent(config)
	if err != nil {
		t.Fatalf("Failed to create web agent: %v", err)
	}

	if agent == nil {
		t.Fatal("Expected non-nil agent")
	}

	if agent.config.OpenAIKey != "test-key" {
		t.Errorf("Expected OpenAI key 'test-key', got '%s'", agent.config.OpenAIKey)
	}
}

func TestWebAgentWithoutAPIKey(t *testing.T) {
	config := AgentConfig{
		OpenAIKey:  "",
		Headless:   true,
		Timeout:    30 * time.Second,
		MaxRetries: 3,
	}

	_, err := NewWebAgent(config)
	if err == nil {
		t.Fatal("Expected error when creating agent without API key")
	}
}

func TestPlaywrightIntegration(t *testing.T) {
	// Skip if no playwright installed
	if os.Getenv("SKIP_BROWSER_TESTS") == "true" {
		t.Skip("Skipping browser tests")
	}

	pw, err := playwright.Run()
	if err != nil {
		t.Skipf("Playwright not available: %v", err)
	}
	defer pw.Stop()

	browser, err := pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(true),
	})
	if err != nil {
		t.Fatalf("Failed to launch browser: %v", err)
	}
	defer browser.Close()

	page, err := browser.NewPage()
	if err != nil {
		t.Fatalf("Failed to create page: %v", err)
	}
	defer page.Close()

	// Test navigation to a simple page
	_, err = page.Goto("data:text/html,<html><body><h1>Test Page</h1></body></html>")
	if err != nil {
		t.Fatalf("Failed to navigate to test page: %v", err)
	}

	title, err := page.Title()
	if err != nil {
		t.Fatalf("Failed to get page title: %v", err)
	}

	if title == "" {
		t.Error("Expected non-empty page title")
	}
}

func TestMapToJSON(t *testing.T) {
	testMap := map[string]string{
		"name":  "John Doe",
		"email": "john@example.com",
	}

	result := mapToJSON(testMap)
	
	if result == "" {
		t.Error("Expected non-empty JSON result")
	}

	// Should contain the keys
	if !contains(result, "name") || !contains(result, "email") {
		t.Error("JSON result should contain map keys")
	}
}

func TestParseFormData(t *testing.T) {
	input := "name=John Doe,email=john@example.com,age=30"
	result := parseFormData(input)

	expected := map[string]string{
		"name":  "John Doe",
		"email": "john@example.com",
		"age":   "30",
	}

	if len(result) != len(expected) {
		t.Errorf("Expected %d items, got %d", len(expected), len(result))
	}

	for key, expectedValue := range expected {
		if actualValue, exists := result[key]; !exists {
			t.Errorf("Expected key '%s' not found", key)
		} else if actualValue != expectedValue {
			t.Errorf("Expected value '%s' for key '%s', got '%s'", expectedValue, key, actualValue)
		}
	}
}

func TestFormatFormData(t *testing.T) {
	input := map[string]string{
		"name":  "John Doe",
		"email": "john@example.com",
	}

	result := formatFormData(input)
	
	if result == "" {
		t.Error("Expected non-empty formatted result")
	}

	// Should contain both keys
	if !contains(result, "name") || !contains(result, "email") {
		t.Error("Formatted result should contain all keys")
	}
}

// Integration test (requires OPENAI_API_KEY)
func TestFullIntegration(t *testing.T) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		t.Skip("OPENAI_API_KEY not set, skipping integration test")
	}

	if os.Getenv("SKIP_INTEGRATION_TESTS") == "true" {
		t.Skip("Integration tests disabled")
	}

	config := AgentConfig{
		OpenAIKey:  apiKey,
		Headless:   true,
		Timeout:    30 * time.Second,
		MaxRetries: 3,
	}

	agent, err := NewWebAgent(config)
	if err != nil {
		t.Fatalf("Failed to create agent: %v", err)
	}

	err = agent.Start()
	if err != nil {
		t.Fatalf("Failed to start agent: %v", err)
	}
	defer agent.Stop()

	// Test with a simple HTML page
	result, err := agent.AnalyzePage("data:text/html,<html><body><h1>Test Page</h1><p>This is a test page for the web agent.</p></body></html>")
	if err != nil {
		t.Fatalf("Failed to analyze page: %v", err)
	}

	if !result.Success {
		t.Errorf("Expected successful result, got: %s", result.Message)
	}

	if result.Data == "" {
		t.Error("Expected non-empty analysis data")
	}
}

// Benchmark tests
func BenchmarkAgentCreation(b *testing.B) {
	config := AgentConfig{
		OpenAIKey:  "test-key",
		Headless:   true,
		Timeout:    30 * time.Second,
		MaxRetries: 3,
	}

	for i := 0; i < b.N; i++ {
		_, err := NewWebAgent(config)
		if err != nil {
			b.Fatalf("Failed to create agent: %v", err)
		}
	}
}

func BenchmarkParseFormData(b *testing.B) {
	input := "name=John Doe,email=john@example.com,age=30,city=New York,country=USA"
	
	for i := 0; i < b.N; i++ {
		parseFormData(input)
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || (len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || containsMiddle(s, substr))))
}

func containsMiddle(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}