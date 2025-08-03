# Web Interaction Agent in Go

A powerful web interaction agent built with Go that combines AI intelligence with browser automation to perform complex web tasks autonomously. This repository contains both a simple command-line interface (CLI) for quick tasks and a more structured, reusable `WebAgent` library.

-----

## Features

  - **AI-Powered Analysis**: Uses the Jetify AI SDK to intelligently analyze and summarize webpages.
  - **Smart Form Filling**: Automatically identifies and fills web forms using AI-guided strategies.
  - **Browser Automation**: Leverages Playwright for reliable, cross-browser automation.
  - **Dual Implementation**: Provides both a straightforward CLI tool and a reusable Go library.
  - **Comprehensive Testing**: Includes unit and integration tests to ensure reliability.

-----

## Project Structure

```
.
├── cmd
│   └── cli
│       ├── main.go       # Logic for the simple CLI tool
│       └── main_test.go  # Tests for the CLI tool
├── main.go               # Logic for the reusable WebAgent library and demo
├── main_test.go          # Tests for the WebAgent library
├── index.html            # Sample HTML form for local testing
├── Makefile              # Helper commands for installation, running, and testing
├── go.mod                # Go module definition
├── go.sum                # Go module dependencies
└── README.md             # This file
```

-----

## Prerequisites

  * Go 1.24 or higher
  * An active OpenAI API key
  * A stable internet connection

-----

## Installation

1.  **Clone the repository:**

    ```bash
    git clone https://github.com/IkehAkinyemi/draftdev-jetify.git
    cd draftdev-jetify
    ```

2.  **Install Go dependencies:**

    ```bash
    go mod tidy
    ```

3.  **Install Playwright browsers and dependencies:**

    ```bash
    go run github.com/playwright-community/playwright-go/cmd/playwright@v0.4901.0 install --with-deps
    ```

4.  **Set your OpenAI API key:**
    Create a file named `.env.local` in the root directory and add your key:

    ```
    OPENAI_API_KEY="your-api-key-here"
    ```

    Alternatively, you can export it in your terminal for the current session:

    ```bash
    export OPENAI_API_KEY="your-api-key-here"
    ```

-----

## Usage

This project offers two ways to run the agent: as a simple CLI tool or as a demonstration of the `WebAgent` library.

### 1\. Using the Command-Line Interface (CLI)

The CLI tool is located in `cmd/cli/main.go` and is perfect for quick, one-off tasks.

  * **Analyze a webpage:**

    ```bash
    go run ./cmd/cli -action=analyze -url=https://news.ycombinator.com
    ```

  * **Fill a local web form:**
    First, serve the included `index.html` file using the Makefile command:

    ```bash
    # This will start a server on http://localhost:8080
    make serve-form
    ```

    Then, in a **new terminal**, run the form-filling command:

    ```bash
    # Make sure to export your API key in the new terminal as well
    export OPENAI_API_KEY="your-api-key-here"
    go run ./cmd/cli -action=fill-form \
      -url=http://localhost:8080/index.html \
      -form-data="name=John Doe,email=john@example.com,message=Hello Agent"
    ```

### 2\. Using the WebAgent Library

The `main.go` file at the root demonstrates how to use the `WebAgent` as a reusable library in your own Go applications. It shows how to configure the agent, start it, call its methods (`AnalyzePage`, `FillForm`), and stop it gracefully.

  * **Run the library demonstration:**
    This command will run the example tasks defined in the root `main.go` file.
    ```bash
    make run-web-demo
    ```

-----

## Makefile Commands

The `Makefile` provides several shortcuts for common tasks:

  * `make setup`: Installs all Go and Playwright dependencies.
  * `make test`: Runs all unit and integration tests for the project.
  * `make run-demo`: Runs the CLI tool to analyze Hacker News.
  * `make run-web-demo`: Runs the `WebAgent` library demonstration.
  * `make serve-form`: Starts a local web server for `index.html`.
  * `make clean`: Removes generated screenshot files.

-----

## Dependencies

  * **[Jetify AI SDK](https://github.com/jetify-com/ai)**: Unified AI interface for Go.
  * **[Playwright Go](https://github.com/playwright-community/playwright-go)**: Powerful browser automation library.