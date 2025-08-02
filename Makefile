.PHONY: setup install-deps install-browsers run-demo analyze fill-form clean

# Setup everything
setup: install-deps install-browsers
	@echo "✅ Setup complete! Set your OPENAI_API_KEY and run 'make run-demo'"

# Install Go dependencies
install-deps:
	@echo "📦 Installing Go dependencies..."
	go mod tidy

# Install Playwright browsers
install-browsers:
	@echo "🌐 Installing Playwright browsers..."
	go run github.com/playwright-community/playwright-go/cmd/playwright@v0.4901.0 install --with-deps

# Run demo (analyze Hacker News)
run-demo:
	@echo "🚀 Running demo - analyzing Hacker News..."
	go run cli_main.go -url="https://news.ycombinator.com" -action="analyze" -headless=false

# Analyze a specific URL
analyze:
	@if [ -z "$(URL)" ]; then \
		echo "❌ Please provide a URL: make analyze URL=https://example.com"; \
	else \
		echo "🔍 Analyzing $(URL)..."; \
		go run cli_main.go -url="$(URL)" -action="analyze" -headless=false; \
	fi

# Fill a form (example)
fill-form:
	@if [ -z "$(URL)" ]; then \
		echo "❌ Please provide a URL and form data:"; \
		echo "make fill-form URL=https://httpbin.org/forms/post DATA='name=John Doe,email=john@example.com'"; \
	else \
		echo "📝 Filling form at $(URL)..."; \
		go run cli_main.go -url="$(URL)" -action="fill-form" -form-data="$(DATA)" -headless=false; \
	fi

# Clean up generated files
clean:
	@echo "🧹 Cleaning up..."
	rm -f *.png *.jpg *.jpeg
	go clean

# Show help
help:
	@echo "Web Interaction Agent - Available Commands:"
	@echo ""
	@echo "  setup          - Install dependencies and browsers"
	@echo "  run-demo       - Run demo analyzing Hacker News"
	@echo "  analyze        - Analyze a webpage: make analyze URL=https://example.com"
	@echo "  fill-form      - Fill a form: make fill-form URL=https://example.com DATA='name=John,email=john@test.com'"
	@echo "  clean          - Remove generated files"
	@echo "  help           - Show this help message"
	@echo ""
	@echo "Environment variables:"
	@echo "  OPENAI_API_KEY - Required for AI functionality"