package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/playwright-community/playwright-go"
	"go.jetify.com/ai"
	"go.jetify.com/ai/api"
	"go.jetify.com/ai/provider/openai"
)

func main() {
	// Command-line flags
	var (
		url      = flag.String("url", "", "URL to analyze or interact with")
		action   = flag.String("action", "analyze", "Action to perform: analyze or fill-form")
		headless = flag.Bool("headless", true, "Run browser in headless mode")
		data     = flag.String("form-data", "", "Form data as key=value pairs separated by commas")
	)
	flag.Parse()

	if *url == "" {
		log.Fatal("URL is required. Use -url flag to specify the target URL")
	}

	// Get OpenAI API key
	openaiKey := os.Getenv("OPENAI_API_KEY")
	if openaiKey == "" {
		log.Fatal("OPENAI_API_KEY environment variable is required")
	}

	// Initialize AI model
	model := openai.NewLanguageModel("gpt-4o")

	// Start Playwright
	pw, err := playwright.Run()
	if err != nil {
		log.Fatalf("could not start playwright: %v", err)
	}
	defer pw.Stop()

	// Launch browser
	browser, err := pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(*headless),
	})
	if err != nil {
		log.Fatalf("could not launch browser: %v", err)
	}
	defer browser.Close()

	// Create new page
	page, err := browser.NewPage()
	if err != nil {
		log.Fatalf("could not create page: %v", err)
	}
	defer page.Close()

	// Navigate to URL
	if _, err = page.Goto(*url); err != nil {
		log.Fatalf("could not navigate to %s: %v", *url, err)
	}

	// Wait for page to load
	page.WaitForLoadState()

	switch *action {
	case "analyze":
		err = analyzePage(page, model, *url)
	case "fill-form":
		if *data == "" {
			log.Fatal("Form data is required for fill-form action. Use -form-data flag")
		}
		formData := parseFormData(*data)
		err = fillForm(page, model, formData)
	default:
		log.Fatalf("Unknown action: %s. Use 'analyze' or 'fill-form'", *action)
	}

	if err != nil {
		log.Fatalf("Action failed: %v", err)
	}
}

func analyzePage(page playwright.Page, model api.LanguageModel, url string) error {
	// Extract page information
	title, _ := page.Title()
	content, _ := page.Locator("body").InnerText()
	
	// Limit content to avoid token limits
	if len(content) > 3000 {
		content = content[:3000] + "..."
	}

	// Create AI prompt for analysis
	prompt := fmt.Sprintf(`Analyze this webpage and provide a clear, structured summary:

URL: %s
Title: %s
Content: %s

Please provide:
1. A brief summary of what this page is about
2. The main purpose or functionality
3. Any notable features or sections
4. Any forms or interactive elements you can identify

Keep your response concise and well-organized.`, url, title, content)

	// Get AI analysis
	response, err := ai.GenerateTextStr(
		context.Background(),
		prompt,
		ai.WithModel(model),
		ai.WithMaxOutputTokens(500),
	)
	if err != nil {
		return fmt.Errorf("AI analysis failed: %w", err)
	}

	// Display results
	fmt.Println("=== PAGE ANALYSIS ===")
	fmt.Printf("URL: %s\n", url)
	fmt.Printf("Title: %s\n", title)
	fmt.Println("\n=== AI ANALYSIS ===")
	
	// Extract text from the response
	if len(response.Content) > 0 {
		if textBlock, ok := response.Content[0].(*api.TextBlock); ok {
			fmt.Println(textBlock.Text)
		}
	}

	// Take and save screenshot
	screenshot, err := page.Screenshot()
	if err == nil {
		err = os.WriteFile("page_analysis.png", screenshot, 0644)
		if err == nil {
			fmt.Println("\n📸 Screenshot saved as 'page_analysis.png'")
		}
	}

	return nil
}

func fillForm(page playwright.Page, model api.LanguageModel, formData map[string]string) error {
	// Check if form exists
	formExists, err := page.Locator("form").Count()
	if err != nil || formExists == 0 {
		return fmt.Errorf("no form found on the page")
	}

	// Get form HTML for AI analysis
	formHTML, err := page.Locator("form").First().InnerHTML()
	if err != nil {
		return fmt.Errorf("could not extract form HTML: %w", err)
	}

	// Create AI prompt for form filling strategy
	prompt := fmt.Sprintf(`You are a web automation expert. Analyze this HTML form and tell me how to fill it with the given data.

Form HTML:
%s

Available data:
%s

Provide specific CSS selectors and values to fill each field. Format your response as:
Field: [CSS selector] -> Value: [value to fill]

Only suggest fields that can be filled with the available data.`, formHTML, formatFormData(formData))

	// Get AI strategy
	response, err := ai.GenerateTextStr(
		context.Background(),
		prompt,
		ai.WithModel(model),
		ai.WithMaxOutputTokens(400),
	)
	if err != nil {
		return fmt.Errorf("AI form analysis failed: %w", err)
	}

	fmt.Println("=== FORM FILLING STRATEGY ===")
	
	// Extract and display text from the response
	if len(response.Content) > 0 {
		if textBlock, ok := response.Content[0].(*api.TextBlock); ok {
			fmt.Println(textBlock.Text)
		}
	}

	fmt.Println("\n=== FILLING FORM ===")
		// Loop through the provided data and fill the form
		for key, value := range formData {
			err := fillField(page, key, value)
			if err != nil {
				fmt.Printf("⚠️  %s\n", err)
			}
		}

		// Take screenshot after filling
		screenshot, err := page.Screenshot()
		if err == nil {
			err = os.WriteFile("form_filled.png", screenshot, 0644)
			if err == nil {
				fmt.Println("\n📸 Screenshot saved as 'form_filled.png'")
			}
		}

		return nil
}

// fillField: helper function to handle different field types
func fillField(page playwright.Page, key, value string) error {
	// A more comprehensive list of selectors to find the field by name, id, or placeholder
	selectors := []string{
		fmt.Sprintf(`[name="%s"]`, key),
		fmt.Sprintf(`[id="%s"]`, key),
		fmt.Sprintf(`[placeholder*="%s" i]`, key), // Case-insensitive placeholder search
	}

	var locator playwright.Locator
	found := false

	// Find the first matching and visible locator
	for _, selector := range selectors {
		l := page.Locator(selector)
		if count, _ := l.Count(); count > 0 {
			locator = l.First() // Use the first match
			if isVisible, _ := locator.IsVisible(); isVisible {
				found = true
				break
			}
		}
	}

	if !found {
		return fmt.Errorf("could not find a visible field for: %s", key)
	}

	rawTagName, err := locator.Evaluate("el => el.tagName", nil)
	if err != nil {
		return fmt.Errorf("could not evaluate tag name for field '%s': %w", key, err)
	}

	tagName, ok := rawTagName.(string)
	if !ok {
		return fmt.Errorf("could not convert tag name to string for field '%s'", key)
	}


	switch tagName {
	case "INPUT", "TEXTAREA":
		inputType, _ := locator.GetAttribute("type")
		if inputType == "checkbox" || inputType == "radio" {
			err = locator.Check()
		} else {
			err = locator.Fill(value)
		}
	case "SELECT":
		// Use SelectOption for dropdowns. This selects by the option's 'value' attribute.
		_, err = locator.SelectOption(playwright.SelectOptionValues{
			Values: &[]string{value},
		})
	default:
		// Default to Fill for any other case, though it may not work
		err = locator.Fill(value)
	}

	if err != nil {
		return fmt.Errorf("could not fill field '%s': %w", key, err)
	}

	fmt.Printf("✅ Filled %s with: %s\n", key, value)
	return nil
}

func parseFormData(data string) map[string]string {
	result := make(map[string]string)
	pairs := strings.Split(data, ",")
	
	for _, pair := range pairs {
		kv := strings.SplitN(strings.TrimSpace(pair), "=", 2)
		if len(kv) == 2 {
			result[strings.TrimSpace(kv[0])] = strings.TrimSpace(kv[1])
		}
	}
	
	return result
}

func formatFormData(data map[string]string) string {
	var parts []string
	for key, value := range data {
		parts = append(parts, fmt.Sprintf("%s: %s", key, value))
	}
	return strings.Join(parts, "\n")
}