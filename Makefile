.PHONY: setup install-deps install-browsers run-cli-demo run-web-demo analyze fill-form test-local-form serve-form test test-cli test-web clean

# Setup everything
setup: install-deps install-browsers

# Install Go dependencies
install-deps:
	go mod tidy

# Install Playwright browsers
install-browsers:
	go run github.com/playwright-community/playwright-go/cmd/playwright@v0.4901.0 install --with-deps

# Run the main CLI demo (analyze Hacker News)
run-demo:
	go run main.go -action="analyze" -url="https://news.ycombinator.com" -headless=false

# Run the WebAgent library demo
run-web-demo:
	go run ./cmd/web

# Analyze a specific URL using the CLI
analyze:
	@if [ -z "$(URL)" ]; then \
		echo "Please provide a URL: make analyze URL=https://example.com"; \
	else \
		go run main.go -url="$(URL)" -action="analyze" -headless=false; \
	fi

# Fill a form using the CLI
fill-form:
	@if [ -z "$(URL)" ]; then \
		echo "Please provide URL and form data:"; \
		echo "make fill-form URL=https://httpbin.org/forms/post DATA='name=John Doe,email=john@example.com'"; \
	else \
		go run main.go -url="$(URL)" -action="fill-form" -form-data="$(DATA)" -headless=false; \
	fi

# Start a local server for testing index.html
serve-form:
	@echo "Starting local server on port 8080..."
	@echo "Test form available at: http://localhost:8080/index.html"
	@echo "Press Ctrl+C to stop"
	python3 -m http.server 8080 2>/dev/null || python -m SimpleHTTPServer 8080

# Test the local form with the CLI
test-local-form:
	@echo "Testing local form with CLI..."
	@echo "Make sure to run 'make serve-form' in another terminal first"
	go run main.go -url="http://localhost:8080/index.html" -action="fill-form" -form-data="name=John Doe,email=john@example.com,message=Test message,category=general" -headless=false

# Run all tests for the entire project
test:
	go test ./...

# Test only the CLI application (root package)
test-cli:
	go test .

# Test only the WebAgent library
test-web:
	go test ./cmd/web

# Clean up generated files
clean:
	rm -f *.png *.jpg *.jpeg
	go clean