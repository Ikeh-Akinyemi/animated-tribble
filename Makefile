.PHONY: setup install-deps install-browsers run-demo run-web-demo analyze fill-form test-local-form serve-form test test-cli test-web clean

# Setup everything
setup: install-deps install-browsers

# Install Go dependencies
install-deps:
	go mod tidy

# Install Playwright browsers
install-browsers:
	go run github.com/playwright-community/playwright-go/cmd/playwright@v0.4901.0 install --with-deps

# Run CLI demo (analyze Hacker News)
run-demo:
	go run cmd/cli/main.go -url="https://news.ycombinator.com" -action="analyze" -headless=false

# Run web agent library demo
run-web-demo:
	go run main.go

# Analyze a specific URL (CLI)
analyze:
	@if [ -z "$(URL)" ]; then \
		echo "Please provide a URL: make analyze URL=https://example.com"; \
	else \
		go run cmd/cli/main.go -url="$(URL)" -action="analyze" -headless=false; \
	fi

# Fill a form (CLI)
fill-form:
	@if [ -z "$(URL)" ]; then \
		echo "Please provide URL and form data:"; \
		echo "make fill-form URL=https://httpbin.org/forms/post DATA='name=John Doe,email=john@example.com'"; \
	else \
		go run cmd/cli/main.go -url="$(URL)" -action="fill-form" -form-data="$(DATA)" -headless=false; \
	fi

# Start local server and test with our HTML form
serve-form:
	@echo "Starting local server on port 8080..."
	@echo "Test form available at: http://localhost:8080/test-form.html"
	@echo "Press Ctrl+C to stop"
	python3 -m http.server 8080 2>/dev/null || python -m SimpleHTTPServer 8080

# Test local form with CLI
test-local-form:
	@echo "Testing local form with CLI..."
	@echo "Make sure to run 'make serve-form' in another terminal first"
	go run cmd/cli/main.go -url="http://localhost:8080/index.html" -action="fill-form" -form-data="name=John Doe,email=john@example.com,message=Test message,category=general" -headless=false

# Test local form with file:// URL
test-form-file:
	@echo "Testing form with file:// URL..."
	go run cmd/cli/main.go -url="file://$(PWD)/index.html" -action="fill-form" -form-data="name=John Doe,email=john@example.com,message=Test message,category=general" -headless=false

# Run all tests
test:
	go test ./...

# Test CLI
test-cli:
	go test ./cmd/cli/

# Test web agent
test-web:
	go test .

# Clean up generated files
clean:
	rm -f *.png *.jpg *.jpeg
	go clean