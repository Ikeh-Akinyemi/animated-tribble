# Web Interaction Agent in Go

A powerful web interaction agent built with Go that combines AI intelligence with browser automation to perform complex web tasks autonomously.

## Features

- **AI-Powered Analysis**: Uses Jetify AI SDK to intelligently analyze webpages
- **Smart Form Filling**: Automatically fills forms using AI-guided strategies  
- **Browser Automation**: Leverages Playwright for reliable cross-browser automation
- **Screenshot Capture**: Takes screenshots for visual verification of actions
- **Structured Results**: Returns detailed JSON results for all operations

## Prerequisites

- Go 1.24 or higher
- OpenAI API key
- Internet connection for AI API calls

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd web-agent
```

2. Install Go dependencies:
```bash
go mod tidy
```

3. Install Playwright browsers:
```bash
go run github.com/playwright-community/playwright-go/cmd/playwright@v0.4901.0 install --with-deps
```

4. Set your OpenAI API key:
```bash
export OPENAI_API_KEY="your-api-key-here"
```

## Usage

### Basic Example

```bash
go run main.go
```

### Custom Usage

The agent supports two main operations:

#### 1. Page Analysis
Analyzes any webpage and extracts key information:
```go
result, err := agent.AnalyzePage("https://example.com")
```

#### 2. Form Filling
Intelligently fills forms with provided data:
```go
formData := map[string]string{
    "name": "John Doe",
    "email": "john@example.com",
}
result, err := agent.FillForm("https://example.com/form", formData)
```

## Configuration

The agent can be configured with various options:

```go
config := AgentConfig{
    OpenAIKey:  "your-api-key",
    Headless:   true,  // Run browser in headless mode
    Timeout:    30 * time.Second,
    MaxRetries: 3,
}
```

## Project Structure

```
web-agent/
├── main.go           # Main application logic
├── go.mod           # Go module definition
├── go.sum           # Go module checksums
└── README.md        # This file
```

## How It Works

1. **Initialization**: The agent starts a Playwright browser instance and initializes the Jetify AI SDK
2. **Page Navigation**: Uses Playwright to navigate to the target webpage
3. **Content Extraction**: Extracts page content including HTML, text, and form elements
4. **AI Analysis**: Sends extracted content to GPT-4 via Jetify AI SDK for intelligent analysis
5. **Action Execution**: Performs actions based on AI recommendations (form filling, clicking, etc.)
6. **Result Capture**: Takes screenshots and returns structured results

## Example Output

```json
{
  "success": true,
  "message": "Page analyzed successfully",
  "data": "{\"summary\": \"Hacker News homepage showing top stories\", \"main_content\": \"Technology news and discussion platform\"}",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

## Dependencies

- [Jetify AI SDK](https://github.com/jetify-com/ai) - Unified AI interface for Go
- [Playwright Go](https://github.com/playwright-community/playwright-go) - Browser automation
- OpenAI GPT-4 - Language model for intelligent analysis

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Troubleshooting

### Common Issues

1. **Browser installation fails**: 
   - Ensure you have sufficient permissions
   - Try running with `--with-deps` flag

2. **OpenAI API errors**:
   - Verify your API key is correct
   - Check your OpenAI account has sufficient credits

3. **Page loading timeout**:
   - Increase the timeout value in configuration
   - Check your internet connection

### Support

For issues and questions:
- Check the [Jetify AI SDK documentation](https://github.com/jetify-com/ai)
- Review [Playwright Go examples](https://github.com/playwright-community/playwright-go/tree/main/examples)
- Open an issue in this repository