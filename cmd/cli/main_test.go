package main

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/playwright-community/playwright-go"
	"go.jetify.com/ai/api"
	"go.jetify.com/ai/provider/openai"
)

// MockLanguageModel for testing without API calls
type MockLanguageModel struct{}

func (m *MockLanguageModel) GenerateText(ctx context.Context, prompt string, opts ...interface{}) (api.Response, error) {
	// Mock response based on prompt content
	var responseText string
	if strings.Contains(prompt, "analyze") || strings.Contains(prompt, "webpage") {
		responseText = `This is a mock analysis of the webpage. The page appears to be a test form with the following features:

1. A brief summary: This is a contact form for testing web agents
2. Main purpose: Collecting user contact information and inquiries
3. Notable features: Multiple input fields, dropdown selection, textarea for messages
4. Interactive elements: Name field, email field, phone field, company field, category dropdown, message textarea, newsletter checkbox, and submit button`
	} else if strings.Contains(prompt, "form") {
		responseText = `Field: input[name="name"] -> Value: John Doe
Field: input[name="email"] -> Value: john@example.com
Field: textarea[name="message"] -> Value: This is a test message from the AI agent
Field: select[name="category"] -> Value: general`
	} else {
		responseText = "Mock AI response"
	}

	return api.Response{
		Content: []api.ContentBlock{
			&api.TextBlock{Text: responseText},
		},
	}, nil
}

func TestParseFormData(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected map[string]string
	}{
		{
			name:  "single key-value pair",
			input: "name=John Doe",
			expected: map[string]string{
				"name": "John Doe",
			},
		},
		{
			name:  "multiple key-value pairs",
			input: "name=John Doe,email=john@example.com,message=Hello World",
			expected: map[string]string{
				"name":    "John Doe",
				"email":   "john@example.com",
				"message": "Hello World",
			},
		},
		{
			name:  "with spaces around values",
			input: "name = John Doe , email = john@example.com",
			expected: map[string]string{
				"name":  "John Doe",
				"email": "john@example.com",
			},
		},
		{
			name:     "empty string",
			input:    "",
			expected: map[string]string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseFormData(tt.input)
			
			if len(result) != len(tt.expected) {
				t.Errorf("Expected %d items, got %d", len(tt.expected), len(result))
				return
			}
			
			for key, expectedValue := range tt.expected {
				if actualValue, exists := result[key]; !exists {
					t.Errorf("Expected key %s not found", key)
				} else if actualValue != expectedValue {
					t.Errorf("For key %s, expected %s, got %s", key, expectedValue, actualValue)
				}
			}
		})
	}
}

func TestFormatFormData(t *testing.T) {
	data := map[string]string{
		"name":    "John Doe",
		"email":   "john@example.com",
		"message": "Hello World",
	}
	
	result := formatFormData(data)
	
	// Check that all key-value pairs are included
	for key, value := range data {
		expected := key + ": " + value
		if !strings.Contains(result, expected) {
			t.Errorf("Expected formatted string to contain %s", expected)
		}
	}
}

func TestAnalyzePageWithMockServer(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Skip if no OPENAI_API_KEY (for CI/CD)
	if os.Getenv("OPENAI_API_KEY") == "" {
		t.Skip("OPENAI_API_KEY not set, skipping integration test")
	}

	// Create a temporary HTML file for testing
	htmlContent := `<!DOCTYPE html>
<html>
<head><title>Test Page</title></head>
<body>
	<h1>Test Page</h1>
	<p>This is a test page for web agent analysis.</p>
	<form>
		<input name="test" type="text" placeholder="Test input">
		<button type="submit">Submit</button>
	</form>
</body>
</html>`

	tmpFile, err := os.CreateTemp("", "test-page-*.html")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write([]byte(htmlContent)); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	tmpFile.Close()

	// Set up Playwright
	pw, err := playwright.Run()
	if err != nil {
		t.Fatalf("Could not start playwright: %v", err)
	}
	defer pw.Stop()

	browser, err := pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(true),
	})
	if err != nil {
		t.Fatalf("Could not launch browser: %v", err)
	}
	defer browser.Close()

	page, err := browser.NewPage()
	if err != nil {
		t.Fatalf("Could not create page: %v", err)
	}
	defer page.Close()

	// Navigate to file
	fileURL := "file://" + tmpFile.Name()
	if _, err = page.Goto(fileURL); err != nil {
		t.Fatalf("Could not navigate to test page: %v", err)
	}

	page.WaitForLoadState()

	// Test analysis
	model := openai.NewLanguageModel("gpt-4o")
	err = analyzePage(page, model, fileURL)
	if err != nil {
		t.Errorf("analyzePage failed: %v", err)
	}

	// Check if screenshot was created
	if _, err := os.Stat("page_analysis.png"); os.IsNotExist(err) {
		t.Error("Screenshot was not created")
	} else {
		// Clean up screenshot
		os.Remove("page_analysis.png")
	}
}

func TestFillFormWithMockData(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Skip if no OPENAI_API_KEY
	if os.Getenv("OPENAI_API_KEY") == "" {
		t.Skip("OPENAI_API_KEY not set, skipping integration test")
	}

	// Use the provided HTML form for testing
	htmlContent := `<!DOCTYPE html>
<html>
<head><title>Test Form</title></head>
<body>
	<form>
		<input name="name" type="text" placeholder="Name">
		<input name="email" type="email" placeholder="Email">
		<textarea name="message" placeholder="Message"></textarea>
		<select name="category">
			<option value="">Select</option>
			<option value="general">General</option>
			<option value="support">Support</option>
		</select>
		<button type="submit">Submit</button>
	</form>
</body>
</html>`

	tmpFile, err := os.CreateTemp("", "test-form-*.html")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write([]byte(htmlContent)); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	tmpFile.Close()

	// Set up Playwright
	pw, err := playwright.Run()
	if err != nil {
		t.Fatalf("Could not start playwright: %v", err)
	}
	defer pw.Stop()

	browser, err := pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(true),
	})
	if err != nil {
		t.Fatalf("Could not launch browser: %v", err)
	}
	defer browser.Close()

	page, err := browser.NewPage()
	if err != nil {
		t.Fatalf("Could not create page: %v", err)
	}
	defer page.Close()

	// Navigate to form
	fileURL := "file://" + tmpFile.Name()
	if _, err = page.Goto(fileURL); err != nil {
		t.Fatalf("Could not navigate to test form: %v", err)
	}

	page.WaitForLoadState()

	// Test form filling
	formData := map[string]string{
		"name":     "Test User",
		"email":    "test@example.com",
		"message":  "Test message",
		"category": "general",
	}

	model := openai.NewLanguageModel("gpt-4o")
	err = fillForm(page, model, formData)
	if err != nil {
		t.Errorf("fillForm failed: %v", err)
	}

	// Verify form was filled (check if values are present)
	nameValue, _ := page.Locator("input[name='name']").InputValue()
	if nameValue != "Test User" {
		t.Errorf("Expected name to be 'Test User', got '%s'", nameValue)
	}

	emailValue, _ := page.Locator("input[name='email']").InputValue()
	if emailValue != "test@example.com" {
		t.Errorf("Expected email to be 'test@example.com', got '%s'", emailValue)
	}

	// Clean up screenshot if created
	os.Remove("form_filled.png")
}

// Benchmark tests
func BenchmarkParseFormData(b *testing.B) {
	data := "name=John Doe,email=john@example.com,message=Hello World,category=general,phone=123-456-7890"
	
	for i := 0; i < b.N; i++ {
		parseFormData(data)
	}
}

func BenchmarkFormatFormData(b *testing.B) {
	data := map[string]string{
		"name":     "John Doe",
		"email":    "john@example.com",
		"message":  "Hello World",
		"category": "general",
		"phone":    "123-456-7890",
	}
	
	for i := 0; i < b.N; i++ {
		formatFormData(data)
	}
}