package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

func TestNewWebAgent(t *testing.T) {
	tests := []struct {
		name        string
		config      AgentConfig
		expectError bool
	}{
		{
			name: "valid config",
			config: AgentConfig{
				OpenAIKey:  "test-key",
				Headless:   true,
				Timeout:    30 * time.Second,
				MaxRetries: 3,
			},
			expectError: false,
		},
		{
			name: "missing OpenAI key",
			config: AgentConfig{
				Headless:   true,
				Timeout:    30 * time.Second,
				MaxRetries: 3,
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			agent, err := NewWebAgent(tt.config)
			
			if tt.expectError {
				if err == nil {
					t.Error("Expected error but got none")
				}
				if agent != nil {
					t.Error("Expected nil agent when error occurs")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if agent == nil {
					t.Error("Expected non-nil agent")
				}
				if agent.config.OpenAIKey != tt.config.OpenAIKey {
					t.Errorf("Expected OpenAI key %s, got %s", tt.config.OpenAIKey, agent.config.OpenAIKey)
				}
			}
		})
	}
}

func TestAgentConfigDefaults(t *testing.T) {
	config := AgentConfig{
		OpenAIKey: "test-key",
	}
	
	agent, err := NewWebAgent(config)
	if err != nil {
		t.Fatalf("Failed to create agent: %v", err)
	}
	
	// Test that agent was created with the config
	if agent.config.OpenAIKey != "test-key" {
		t.Errorf("Expected OpenAI key 'test-key', got %s", agent.config.OpenAIKey)
	}
}

func TestMapToJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    map[string]string
		expected string
	}{
		{
			name: "simple map",
			input: map[string]string{
				"name":  "John",
				"email": "john@example.com",
			},
			expected: `{
  "email": "john@example.com",
  "name": "John"
}`,
		},
		{
			name:     "empty map",
			input:    map[string]string{},
			expected: "{}",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := mapToJSON(tt.input)
			
			// Parse both as JSON to compare structure (order might differ)
			var expectedJSON, actualJSON interface{}
			if err := json.Unmarshal([]byte(tt.expected), &expectedJSON); err != nil {
				t.Fatalf("Failed to parse expected JSON: %v", err)
			}
			if err := json.Unmarshal([]byte(result), &actualJSON); err != nil {
				t.Fatalf("Failed to parse actual JSON: %v", err)
			}
			
			expectedStr, _ := json.Marshal(expectedJSON)
			actualStr, _ := json.Marshal(actualJSON)
			
			if string(expectedStr) != string(actualStr) {
				t.Errorf("Expected JSON %s, got %s", string(expectedStr), string(actualStr))
			}
		})
	}
}

func TestTaskResult(t *testing.T) {
	result := TaskResult{
		Success:   true,
		Message:   "Test completed",
		Data:      "Test data",
		Timestamp: time.Now(),
	}
	
	// Test JSON marshaling
	jsonData, err := json.Marshal(result)
	if err != nil {
		t.Errorf("Failed to marshal TaskResult: %v", err)
	}
	
	// Test JSON unmarshaling
	var unmarshaled TaskResult
	if err := json.Unmarshal(jsonData, &unmarshaled); err != nil {
		t.Errorf("Failed to unmarshal TaskResult: %v", err)
	}
	
	if unmarshaled.Success != result.Success {
		t.Errorf("Expected Success %v, got %v", result.Success, unmarshaled.Success)
	}
	if unmarshaled.Message != result.Message {
		t.Errorf("Expected Message %s, got %s", result.Message, unmarshaled.Message)
	}
	if unmarshaled.Data != result.Data {
		t.Errorf("Expected Data %s, got %s", result.Data, unmarshaled.Data)
	}
}

func TestPageAnalysis(t *testing.T) {
	analysis := PageAnalysis{
		Summary:     "Test page summary",
		MainContent: "Main content description",
		ActionItems: []string{"item1", "item2"},
		FormFields: []FormField{
			{
				Name:     "email",
				Type:     "email",
				Required: true,
			},
		},
	}
	
	// Test JSON marshaling
	jsonData, err := json.Marshal(analysis)
	if err != nil {
		t.Errorf("Failed to marshal PageAnalysis: %v", err)
	}
	
	// Test JSON unmarshaling
	var unmarshaled PageAnalysis
	if err := json.Unmarshal(jsonData, &unmarshaled); err != nil {
		t.Errorf("Failed to unmarshal PageAnalysis: %v", err)
	}
	
	if unmarshaled.Summary != analysis.Summary {
		t.Errorf("Expected Summary %s, got %s", analysis.Summary, unmarshaled.Summary)
	}
	if len(unmarshaled.ActionItems) != len(analysis.ActionItems) {
		t.Errorf("Expected %d action items, got %d", len(analysis.ActionItems), len(unmarshaled.ActionItems))
	}
	if len(unmarshaled.FormFields) != len(analysis.FormFields) {
		t.Errorf("Expected %d form fields, got %d", len(analysis.FormFields), len(unmarshaled.FormFields))
	}
}

func TestWebAgentIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Skip if no OPENAI_API_KEY
	if os.Getenv("OPENAI_API_KEY") == "" {
		t.Skip("OPENAI_API_KEY not set, skipping integration test")
	}

	config := AgentConfig{
		OpenAIKey:  os.Getenv("OPENAI_API_KEY"),
		Headless:   true,
		Timeout:    30 * time.Second,
		MaxRetries: 3,
	}

	agent, err := NewWebAgent(config)
	if err != nil {
		t.Fatalf("Failed to create agent: %v", err)
	}

	// Test Start and Stop
	if err := agent.Start(); err != nil {
		t.Fatalf("Failed to start agent: %v", err)
	}

	// Test that browser is running
	if agent.browser == nil {
		t.Error("Browser should be initialized after Start()")
	}

	// Test Stop
	if err := agent.Stop(); err != nil {
		t.Errorf("Failed to stop agent: %v", err)
	}
}

func TestAnalyzePageWithHTMLFile(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Skip if no OPENAI_API_KEY
	if os.Getenv("OPENAI_API_KEY") == "" {
		t.Skip("OPENAI_API_KEY not set, skipping integration test")
	}

	// Create a test HTML file
	htmlContent := `<!DOCTYPE html>
<html>
<head><title>Test Analysis Page</title></head>
<body>
	<h1>Web Agent Test Page</h1>
	<p>This page is used for testing the web agent's analysis capabilities.</p>
	<form id="contact-form">
		<input name="name" type="text" placeholder="Your name">
		<input name="email" type="email" placeholder="Your email">
		<textarea name="message" placeholder="Your message"></textarea>
		<button type="submit">Send</button>
	</form>
</body>
</html>`

	tmpFile, err := os.CreateTemp("", "analysis-test-*.html")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write([]byte(htmlContent)); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	tmpFile.Close()

	config := AgentConfig{
		OpenAIKey:  os.Getenv("OPENAI_API_KEY"),
		Headless:   true,
		Timeout:    30 * time.Second,
		MaxRetries: 3,
	}

	agent, err := NewWebAgent(config)
	if err != nil {
		t.Fatalf("Failed to create agent: %v", err)
	}

	if err := agent.Start(); err != nil {
		t.Fatalf("Failed to start agent: %v", err)
	}
	defer agent.Stop()

	// Test page analysis
	fileURL := "file://" + tmpFile.Name()
	result, err := agent.AnalyzePage(fileURL)
	if err != nil {
		t.Errorf("AnalyzePage failed: %v", err)
	}

	if !result.Success {
		t.Errorf("Expected successful analysis, got: %s", result.Message)
	}

	if result.Data == "" {
		t.Error("Expected analysis data, got empty string")
	}

	if result.Timestamp.IsZero() {
		t.Error("Expected timestamp to be set")
	}

	// Test that the response contains relevant information
	if !strings.Contains(result.Data, "page") && !strings.Contains(result.Data, "form") {
		t.Error("Analysis should mention page or form elements")
	}
}

func TestFillFormWithHTMLFile(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Skip if no OPENAI_API_KEY
	if os.Getenv("OPENAI_API_KEY") == "" {
		t.Skip("OPENAI_API_KEY not set, skipping integration test")
	}

	// Create a test form HTML file
	htmlContent := `<!DOCTYPE html>
<html>
<head><title>Test Form Page</title></head>
<body>
	<form id="test-form">
		<input name="name" type="text" placeholder="Full name">
		<input name="email" type="email" placeholder="Email address">
		<textarea name="message" placeholder="Your message"></textarea>
		<select name="category">
			<option value="">Select category</option>
			<option value="general">General</option>
			<option value="support">Support</option>
			<option value="sales">Sales</option>
		</select>
		<button type="submit">Submit</button>
	</form>
</body>
</html>`

	tmpFile, err := os.CreateTemp("", "form-test-*.html")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write([]byte(htmlContent)); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	tmpFile.Close()

	config := AgentConfig{
		OpenAIKey:  os.Getenv("OPENAI_API_KEY"),
		Headless:   true,
		Timeout:    30 * time.Second,
		MaxRetries: 3,
	}

	agent, err := NewWebAgent(config)
	if err != nil {
		t.Fatalf("Failed to create agent: %v", err)
	}

	if err := agent.Start(); err != nil {
		t.Fatalf("Failed to start agent: %v", err)
	}
	defer agent.Stop()

	// Test form filling
	formData := map[string]string{
		"name":     "John Doe",
		"email":    "john@example.com",
		"message":  "This is a test message",
		"category": "general",
	}

	fileURL := "file://" + tmpFile.Name()
	result, err := agent.FillForm(fileURL, formData)
	if err != nil {
		t.Errorf("FillForm failed: %v", err)
	}

	if !result.Success {
		t.Errorf("Expected successful form filling, got: %s", result.Message)
	}

	if result.Data == "" {
		t.Error("Expected form filling data, got empty string")
	}

	if result.Timestamp.IsZero() {
		t.Error("Expected timestamp to be set")
	}
}

// Benchmark tests
func BenchmarkMapToJSON(b *testing.B) {
	data := map[string]string{
		"name":     "John Doe",
		"email":    "john@example.com",
		"message":  "Hello World",
		"category": "general",
		"phone":    "123-456-7890",
	}
	
	for i := 0; i < b.N; i++ {
		mapToJSON(data)
	}
}

func BenchmarkTaskResultMarshal(b *testing.B) {
	result := TaskResult{
		Success:   true,
		Message:   "Test completed successfully",
		Data:      "Large amount of test data that would be typical for analysis results",
		Timestamp: time.Now(),
	}
	
	for i := 0; i < b.N; i++ {
		json.Marshal(result)
	}
}