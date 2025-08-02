package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/playwright-community/playwright-go"
	"go.jetify.com/ai"
	"go.jetify.com/ai/api"
	"go.jetify.com/ai/provider/openai"
)

// AgentConfig holds configuration for our web agent
type AgentConfig struct {
	OpenAIKey     string
	Headless      bool
	Timeout       time.Duration
	MaxRetries    int
}

// WebAgent represents our intelligent web interaction agent
type WebAgent struct {
	config     AgentConfig
	playwright *playwright.Playwright
	browser    playwright.Browser
	model      api.LanguageModel
}

// TaskResult represents the result of a web interaction task
type TaskResult struct {
	Success     bool      `json:"success"`
	Message     string    `json:"message"`
	Data        string    `json:"data,omitempty"`
	Screenshot  string    `json:"screenshot,omitempty"`
	Timestamp   time.Time `json:"timestamp"`
}

// PageAnalysis represents the AI's analysis of a webpage
type PageAnalysis struct {
	Summary     string `json:"summary"`
	MainContent string `json:"main_content"`
	ActionItems []string `json:"action_items"`
	FormFields  []FormField `json:"form_fields,omitempty"`
}

// FormField represents a form field that can be filled
type FormField struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Required    bool   `json:"required"`
	Placeholder string `json:"placeholder,omitempty"`
	Value       string `json:"value,omitempty"`
}

// NewWebAgent creates a new web interaction agent
func NewWebAgent(config AgentConfig) (*WebAgent, error) {
	if config.OpenAIKey == "" {
		return nil, fmt.Errorf("OpenAI API key is required")
	}

	// Initialize the language model
	model := openai.NewLanguageModel("gpt-4o")

	agent := &WebAgent{
		config: config,
		model:  model,
	}

	return agent, nil
}

// Start initializes the browser automation
func (wa *WebAgent) Start() error {
	pw, err := playwright.Run()
	if err != nil {
		return fmt.Errorf("failed to start playwright: %w", err)
	}
	wa.playwright = pw

	browser, err := pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(wa.config.Headless),
	})
	if err != nil {
		return fmt.Errorf("failed to launch browser: %w", err)
	}
	wa.browser = browser

	return nil
}

// Stop cleanly shuts down the agent
func (wa *WebAgent) Stop() error {
	if wa.browser != nil {
		if err := wa.browser.Close(); err != nil {
			return fmt.Errorf("failed to close browser: %w", err)
		}
	}
	if wa.playwright != nil {
		if err := wa.playwright.Stop(); err != nil {
			return fmt.Errorf("failed to stop playwright: %w", err)
		}
	}
	return nil
}

// AnalyzePage uses AI to analyze and summarize a webpage
func (wa *WebAgent) AnalyzePage(url string) (*TaskResult, error) {
	page, err := wa.browser.NewPage()
	if err != nil {
		return &TaskResult{
			Success:   false,
			Message:   fmt.Sprintf("Failed to create new page: %v", err),
			Timestamp: time.Now(),
		}, err
	}
	defer page.Close()

	// Navigate to the page
	_, err = page.Goto(url, playwright.PageGotoOptions{
		Timeout: playwright.Float(float64(wa.config.Timeout.Milliseconds())),
	})
	if err != nil {
		return &TaskResult{
			Success:   false,
			Message:   fmt.Sprintf("Failed to navigate to %s: %v", url, err),
			Timestamp: time.Now(),
		}, err
	}

	// Wait for page to load
	err = page.WaitForLoadState(playwright.PageWaitForLoadStateOptions{
		State: playwright.LoadStateNetworkidle,
	})
	if err != nil {
		log.Printf("Warning: page may not be fully loaded: %v", err)
	}

	// Extract page content
	title, _ := page.Title()
	content, _ := page.Locator("body").InnerText()
	
	// Limit content to avoid token limits
	if len(content) > 4000 {
		content = content[:4000] + "..."
	}

	// Use AI to analyze the page
	prompt := fmt.Sprintf(`Analyze the following webpage and provide a structured analysis:

URL: %s
Title: %s
Content: %s

Please provide:
1. A brief summary of the page
2. The main content/purpose
3. Any actionable items or forms that could be interacted with
4. If there are forms, list the form fields with their types

Format your response as JSON with the following structure:
{
  "summary": "brief page summary",
  "main_content": "main purpose/content",
  "action_items": ["item1", "item2"],
  "form_fields": [{"name": "field_name", "type": "input_type", "required": true/false}]
}`, url, title, content)

	response, err := ai.GenerateTextStr(
		context.Background(),
		prompt,
		ai.WithModel(wa.model),
		ai.WithMaxOutputTokens(1000),
	)
	if err != nil {
		return &TaskResult{
			Success:   false,
			Message:   fmt.Sprintf("Failed to analyze page with AI: %v", err),
			Timestamp: time.Now(),
		}, err
	}

	// Take a screenshot for reference
	screenshot, err := page.Screenshot()
	if err != nil {
		log.Printf("Warning: failed to take screenshot: %v", err)
	}

	// Extract text from the first content block (assuming it's a TextBlock)
	var responseText string
	if len(response.Content) > 0 {
		if textBlock, ok := response.Content[0].(*api.TextBlock); ok {
			responseText = textBlock.Text
		}
	}

	return &TaskResult{
		Success:     true,
		Message:     "Page analyzed successfully",
		Data:        responseText,
		Screenshot:  fmt.Sprintf("data:image/png;base64,%s", screenshot),
		Timestamp:   time.Now(),
	}, nil
}

// FillForm uses AI to intelligently fill out a form
func (wa *WebAgent) FillForm(url string, formData map[string]string) (*TaskResult, error) {
	page, err := wa.browser.NewPage()
	if err != nil {
		return &TaskResult{
			Success:   false,
			Message:   fmt.Sprintf("Failed to create new page: %v", err),
			Timestamp: time.Now(),
		}, err
	}
	defer page.Close()

	// Navigate to the page
	_, err = page.Goto(url, playwright.PageGotoOptions{
		Timeout: playwright.Float(float64(wa.config.Timeout.Milliseconds())),
	})
	if err != nil {
		return &TaskResult{
			Success:   false,
			Message:   fmt.Sprintf("Failed to navigate to %s: %v", url, err),
			Timestamp: time.Now(),
		}, err
	}

	// Wait for page to load
	err = page.WaitForLoadState(playwright.PageWaitForLoadStateOptions{
		State: playwright.LoadStateNetworkidle,
	})
	if err != nil {
		log.Printf("Warning: page may not be fully loaded: %v", err)
	}

	// Get form HTML for AI analysis
	formHTML, err := page.Locator("form").First().InnerHTML()
	if err != nil {
		return &TaskResult{
			Success:   false,
			Message:   fmt.Sprintf("No form found on page: %v", err),
			Timestamp: time.Now(),
		}, err
	}

	// Use AI to determine how to fill the form
	prompt := fmt.Sprintf(`You are a web automation expert. Analyze this HTML form and create a filling strategy.

Form HTML:
%s

Available data to fill:
%s

You must respond with ONLY valid JSON, no markdown, no code blocks, no explanations. Just the raw JSON:

{
  "fields": [
    {
      "selector": "CSS selector for the field",
      "value": "value to fill",
      "action": "fill|select|check"
    }
  ]
}

Only include fields that can be filled with the available data.`, formHTML, mapToJSON(formData))

	response, err := ai.GenerateTextStr(
		context.Background(),
		prompt,
		ai.WithModel(wa.model),
		ai.WithMaxOutputTokens(800),
		ai.WithResponseFormat(&api.ResponseFormat{Type: "json"}),
	)
	if err != nil {
		return &TaskResult{
			Success:   false,
			Message:   fmt.Sprintf("Failed to get AI form strategy: %v", err),
			Timestamp: time.Now(),
		}, err
	}

	// Parse AI response and execute form filling
	var strategy struct {
		Fields []struct {
			Selector string `json:"selector"`
			Value    string `json:"value"`
			Action   string `json:"action"`
		} `json:"fields"`
	}

	// Extract text from the response
	var responseText string
	if len(response.Content) > 0 {
		if textBlock, ok := response.Content[0].(*api.TextBlock); ok {
			responseText = textBlock.Text
		}
	}

	// Clean up response text - remove markdown code blocks if present
	responseText = strings.TrimSpace(responseText)
	if strings.HasPrefix(responseText, "```json") {
		responseText = strings.TrimPrefix(responseText, "```json")
		responseText = strings.TrimSuffix(responseText, "```")
		responseText = strings.TrimSpace(responseText)
	} else if strings.HasPrefix(responseText, "```") {
		responseText = strings.TrimPrefix(responseText, "```")
		responseText = strings.TrimSuffix(responseText, "```")
		responseText = strings.TrimSpace(responseText)
	}

	// Try to parse JSON from AI response
	if err := json.Unmarshal([]byte(responseText), &strategy); err != nil {
		// If JSON parsing fails, fall back to simple form filling
		log.Printf("Warning: Could not parse AI strategy as JSON, using fallback method: %v", err)
		return wa.fallbackFormFilling(page, formData, responseText)
	}

	// Fill the form based on AI strategy
	for _, field := range strategy.Fields {
		var err error
		switch field.Action {
		case "fill":
			err = page.Locator(field.Selector).Fill(field.Value)
		case "select":
			_, err = page.Locator(field.Selector).SelectOption(playwright.SelectOptionValues{
				Values: &[]string{field.Value},
			})
		case "check":
			err = page.Locator(field.Selector).Check()
		}
		
		if err != nil {
			log.Printf("Warning: failed to fill field %s: %v", field.Selector, err)
		} else {
			fmt.Printf("Successfully executed %s action on %s with value: %s\n", field.Action, field.Selector, field.Value)
		}
	}

	// Take screenshot after filling
	screenshot, err := page.Screenshot()
	if err != nil {
		log.Printf("Warning: failed to take screenshot: %v", err)
	}

	return &TaskResult{
		Success:     true,
		Message:     "Form filled successfully using AI strategy",
		Data:        responseText,
		Screenshot:  fmt.Sprintf("data:image/png;base64,%s", screenshot),
		Timestamp:   time.Now(),
	}, nil
}

// fallbackFormFilling provides a simple fallback when AI JSON parsing fails
func (wa *WebAgent) fallbackFormFilling(page playwright.Page, formData map[string]string, aiResponse string) (*TaskResult, error) {
	fmt.Println("Using fallback form filling strategy...")
	
	// Simple form filling based on common patterns
	for key, value := range formData {
		selectors := []string{
			fmt.Sprintf(`input[name="%s"]`, key),
			fmt.Sprintf(`input[id="%s"]`, key),
			fmt.Sprintf(`textarea[name="%s"]`, key),
			fmt.Sprintf(`select[name="%s"]`, key),
			fmt.Sprintf(`select[id="%s"]`, key),
		}

		filled := false
		for _, selector := range selectors {
			if count, _ := page.Locator(selector).Count(); count > 0 {
				var err error
				// Check if it's a select element
				if strings.Contains(selector, "select") {
					_, err = page.Locator(selector).SelectOption(playwright.SelectOptionValues{
						Values: &[]string{value},
					})
					if err == nil {
						fmt.Printf("Selected %s with: %s\n", key, value)
						filled = true
						break
					}
				} else {
					// Regular input/textarea
					err = page.Locator(selector).Fill(value)
					if err == nil {
						fmt.Printf("Filled %s with: %s\n", key, value)
						filled = true
						break
					}
				}
			}
		}

		if !filled {
			fmt.Printf("Could not find field for: %s\n", key)
		}
	}

	// Take screenshot after filling
	screenshot, err := page.Screenshot()
	if err != nil {
		log.Printf("Warning: failed to take screenshot: %v", err)
	}

	return &TaskResult{
		Success:     true,
		Message:     "Form filled successfully using fallback strategy",
		Data:        aiResponse,
		Screenshot:  fmt.Sprintf("data:image/png;base64,%s", screenshot),
		Timestamp:   time.Now(),
	}, nil
}

// mapToJSON converts a map to JSON string for prompts
func mapToJSON(m map[string]string) string {
	data, _ := json.MarshalIndent(m, "", "  ")
	return string(data)
}

func main() {
	// Get OpenAI API key from environment
	openaiKey := os.Getenv("OPENAI_API_KEY")
	if openaiKey == "" {
		log.Fatal("OPENAI_API_KEY environment variable is required")
	}

	// Configure the agent
	config := AgentConfig{
		OpenAIKey:  openaiKey,
		Headless:   false, // Set to true for production
		Timeout:    30 * time.Second,
		MaxRetries: 3,
	}

	// Create and start the agent
	agent, err := NewWebAgent(config)
	if err != nil {
		log.Fatalf("Failed to create agent: %v", err)
	}

	err = agent.Start()
	if err != nil {
		log.Fatalf("Failed to start agent: %v", err)
	}
	defer agent.Stop()

	// Example 1: Analyze a webpage
	fmt.Println("=== Analyzing Hacker News ===")
	result, err := agent.AnalyzePage("https://news.ycombinator.com")
	if err != nil {
		log.Printf("Error analyzing page: %v", err)
	} else {
		fmt.Printf("Success: %v\n", result.Success)
		fmt.Printf("Message: %s\n", result.Message)
		if result.Data != "" {
			var analysis PageAnalysis
			if err := json.Unmarshal([]byte(result.Data), &analysis); err == nil {
				fmt.Printf("Summary: %s\n", analysis.Summary)
				fmt.Printf("Main Content: %s\n", analysis.MainContent)
			} else {
				// If JSON parsing fails, just print the raw response
				fmt.Printf("AI Response: %s\n", result.Data)
			}
		}
	}

	// Example 2: Fill a form (using a demo form)
	fmt.Println("\n=== Filling Demo Form ===")
	formData := map[string]string{
		"name":    "John Doe",
		"email":   "john@example.com",
		"message": "This is a test message from the AI agent",
	}
	
	result, err = agent.FillForm("https://httpbin.org/forms/post", formData)
	if err != nil {
		log.Printf("Error filling form: %v", err)
	} else {
		fmt.Printf("Success: %v\n", result.Success)
		fmt.Printf("Message: %s\n", result.Message)
	}

	fmt.Println("\n=== Agent completed all tasks ===")
}