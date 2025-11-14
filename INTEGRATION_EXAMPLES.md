# Integration Examples

This document provides practical examples for using `go-api-tester` as a library in your Go projects.

## Table of Contents

1. [Basic Usage](#basic-usage)
2. [Custom Configuration](#custom-configuration)
3. [Error Handling](#error-handling)
4. [In Test Suites](#in-test-suites)
5. [Integration with CI/CD](#integrating-with-cicd)
6. [Advanced Patterns](#advanced-patterns)

## Basic Usage

### Simplest Integration

```go
package main

import (
    "log"
    "github.com/bostud/go-api-tester/api"
    "github.com/bostud/go-api-tester/config"
)

func main() {
    // Load config from environment variables
    cfg := config.FromEnv()
    
    // Create tester
    tester, err := api.New(cfg)
    if err != nil {
        log.Fatal("Failed to create tester:", err)
    }
    defer tester.Close()
    
    // Load tests from ./tests directory
    tests, err := tester.LoadTests("")
    if err != nil {
        log.Fatal("Failed to load tests:", err)
    }
    
    // Run tests
    results := tester.RunTests(tests)
    
    // Check results
    if results.FailCount > 0 {
        log.Fatalf("Tests failed: %d failures", results.FailCount)
    }
    
    log.Printf("All %d tests passed!", results.PassCount)
}
```

### With Environment Variables

```bash
GO_API_TESTER_TESTS_DIR=./api-tests \
GO_API_TESTER_TIMEOUT=60s \
GO_API_TESTER_LOG_LEVEL=debug \
go run main.go
```

## Custom Configuration

### Programmatically Set Configuration

```go
package main

import (
    "log"
    "time"
    "github.com/bostud/go-api-tester/api"
    "github.com/bostud/go-api-tester/config"
)

func main() {
    // Create custom configuration
    cfg := &config.Config{
        TestsDir:    "./integration-tests",
        HTTPTimeout: 60 * time.Second,
        BaseURL:     "https://api.example.com",
        LogLevel:    config.LogLevelDebug,
    }
    
    // Create tester with custom config
    tester, err := api.New(cfg)
    if err != nil {
        log.Fatal(err)
    }
    defer tester.Close()
    
    // Continue as normal
    tests, _ := tester.LoadTests("")
    results := tester.RunTests(tests)
    
    log.Printf("Passed: %d, Failed: %d, Skipped: %d",
        results.PassCount, results.FailCount, results.SkipCount)
}
```

### Configuration from Environment with Overrides

```go
package main

import (
    "log"
    "time"
    "github.com/bostud/go-api-tester/api"
    "github.com/bostud/go-api-tester/config"
)

func main() {
    // Start with environment variables
    cfg := config.FromEnv()
    
    // Override specific values if needed
    if os.Getenv("CUSTOM_TESTS_DIR") != "" {
        cfg.TestsDir = os.Getenv("CUSTOM_TESTS_DIR")
    }
    
    // Force different timeout for staging vs production
    if os.Getenv("ENV") == "staging" {
        cfg.HTTPTimeout = 120 * time.Second
    }
    
    tester, _ := api.New(cfg)
    defer tester.Close()
    
    tests, _ := tester.LoadTests("")
    results := tester.RunTests(tests)
}
```

## Error Handling

### Comprehensive Error Handling

```go
package main

import (
    "fmt"
    "log"
    "os"
    "github.com/bostud/go-api-tester/api"
    "github.com/bostud/go-api-tester/config"
)

func runTests() error {
    cfg := config.FromEnv()
    
    // Create tester
    tester, err := api.New(cfg)
    if err != nil {
        return fmt.Errorf("failed to initialize tester: %w", err)
    }
    defer tester.Close()
    
    // Load tests
    tests, err := tester.LoadTests(cfg.TestsDir)
    if err != nil {
        return fmt.Errorf("failed to load tests from %s: %w", cfg.TestsDir, err)
    }
    
    if len(tests) == 0 {
        return fmt.Errorf("no tests found in %s", cfg.TestsDir)
    }
    
    // Run tests
    results := tester.RunTests(tests)
    
    // Report results
    fmt.Printf("\n=== Test Results ===\n")
    fmt.Printf("Total: %d\n", results.TotalTests)
    fmt.Printf("Passed: %d\n", results.PassCount)
    fmt.Printf("Failed: %d\n", results.FailCount)
    fmt.Printf("Skipped: %d\n", results.SkipCount)
    
    // Report failed tests
    if results.FailCount > 0 {
        fmt.Println("\nFailed Tests:")
        for testName, err := range results.FailedTests {
            fmt.Printf("  - %s: %v\n", testName, err)
        }
    }
    
    // Return error if tests failed
    if results.FailCount > 0 {
        return fmt.Errorf("%d test(s) failed", results.FailCount)
    }
    
    return nil
}

func main() {
    if err := runTests(); err != nil {
        log.Fatal(err)
    }
}
```

## In Test Suites

### Using in Go Testing Framework

```go
package integration

import (
    "testing"
    "github.com/bostud/go-api-tester/api"
    "github.com/bostud/go-api-tester/config"
)

func TestAPIEndpoints(t *testing.T) {
    cfg := &config.Config{
        TestsDir:    "./testdata/api-tests",
        HTTPTimeout: 30 * time.Second,
        LogLevel:    config.LogLevelInfo,
    }
    
    tester, err := api.New(cfg)
    if err != nil {
        t.Fatalf("Failed to create tester: %v", err)
    }
    defer tester.Close()
    
    tests, err := tester.LoadTests("")
    if err != nil {
        t.Fatalf("Failed to load tests: %v", err)
    }
    
    results := tester.RunTests(tests)
    
    if results.FailCount > 0 {
        t.Errorf("Expected 0 failures, got %d", results.FailCount)
    }
    
    if results.PassCount < len(tests) {
        t.Errorf("Expected all %d tests to pass, got %d",
            len(tests), results.PassCount)
    }
}

func TestSpecificTestFile(t *testing.T) {
    cfg := &config.Config{
        TestsDir: "./testdata",
    }
    
    tester, _ := api.New(cfg)
    defer tester.Close()
    
    // Load only from specific directory
    tests, err := tester.LoadTests("./testdata/auth-tests")
    if err != nil {
        t.Fatalf("Failed to load auth tests: %v", err)
    }
    
    results := tester.RunTests(tests)
    
    if results.FailCount > 0 {
        t.Fatalf("Auth tests failed")
    }
}
```

## Integrating with CI/CD

### GitHub Actions Example

```yaml
name: API Tests

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    
    steps:
      - uses: actions/checkout@v2
      
      - name: Set up Go
        uses: actions/setup-go@v2
        with:
          go-version: 1.20
      
      - name: Download go-api-tester
        run: go get github.com/bostud/go-api-tester
      
      - name: Run API tests
        env:
          GO_API_TESTER_TESTS_DIR: ./api-tests
          GO_API_TESTER_TIMEOUT: 60s
          GO_API_TESTER_LOG_LEVEL: info
          API_BASE_URL: ${{ secrets.API_BASE_URL }}
        run: go run main.go
```

### Docker Integration

```dockerfile
FROM golang:1.20-alpine

WORKDIR /app

# Copy test files
COPY api-tests/ ./api-tests/

# Download dependencies
RUN go get github.com/bostud/go-api-tester

# Create test runner
RUN cat > main.go << 'EOF'
package main

import (
    "log"
    "os"
    "github.com/bostud/go-api-tester/api"
    "github.com/bostud/go-api-tester/config"
)

func main() {
    cfg := config.FromEnv()
    tester, _ := api.New(cfg)
    defer tester.Close()
    
    tests, _ := tester.LoadTests("")
    results := tester.RunTests(tests)
    
    if results.FailCount > 0 {
        os.Exit(1)
    }
}
EOF

# Run tests
CMD ["go", "run", "main.go"]
```

## Advanced Patterns

### Multiple Test Directories

```go
package main

import (
    "fmt"
    "github.com/bostud/go-api-tester/api"
    "github.com/bostud/go-api-tester/config"
)

func runTestSuite(name, dir string) error {
    cfg := &config.Config{
        TestsDir: dir,
    }
    
    tester, _ := api.New(cfg)
    defer tester.Close()
    
    tests, err := tester.LoadTests("")
    if err != nil {
        return err
    }
    
    fmt.Printf("\n📋 Running %s...\n", name)
    results := tester.RunTests(tests)
    
    fmt.Printf("✅ Passed: %d\n", results.PassCount)
    if results.FailCount > 0 {
        fmt.Printf("❌ Failed: %d\n", results.FailCount)
        return fmt.Errorf("%s failed", name)
    }
    
    return nil
}

func main() {
    suites := map[string]string{
        "Auth Tests":   "./tests/auth",
        "User Tests":   "./tests/users",
        "Post Tests":   "./tests/posts",
    }
    
    failed := 0
    for name, dir := range suites {
        if err := runTestSuite(name, dir); err != nil {
            failed++
        }
    }
    
    if failed > 0 {
        fmt.Printf("\n❌ %d test suite(s) failed\n", failed)
        os.Exit(1)
    }
    
    fmt.Println("\n✅ All test suites passed!")
}
```

### Conditional Test Execution

```go
package main

import (
    "fmt"
    "os"
    "github.com/bostud/go-api-tester/api"
    "github.com/bostud/go-api-tester/config"
)

func shouldRunTests(env string) bool {
    // Don't run expensive tests in dev
    if env == "dev" && os.Getenv("SKIP_INTEGRATION") != "" {
        return false
    }
    return true
}

func getTestConfig(env string) *config.Config {
    cfg := config.FromEnv()
    
    // Different timeouts for different environments
    switch env {
    case "local":
        cfg.HTTPTimeout = 10 * time.Second
    case "staging":
        cfg.HTTPTimeout = 30 * time.Second
    case "production":
        cfg.HTTPTimeout = 60 * time.Second
    }
    
    return cfg
}

func main() {
    env := os.Getenv("ENV")
    if env == "" {
        env = "dev"
    }
    
    if !shouldRunTests(env) {
        fmt.Println("⏭️  Skipping tests in dev mode")
        return
    }
    
    cfg := getTestConfig(env)
    tester, _ := api.New(cfg)
    defer tester.Close()
    
    tests, _ := tester.LoadTests("")
    results := tester.RunTests(tests)
    
    fmt.Printf("Results in %s environment:\n", env)
    fmt.Printf("  Passed: %d\n", results.PassCount)
    fmt.Printf("  Failed: %d\n", results.FailCount)
}
```

### Retry Logic Wrapper

```go
package main

import (
    "fmt"
    "time"
    "github.com/bostud/go-api-tester/api"
    "github.com/bostud/go-api-tester/config"
)

func runTestsWithRetry(maxRetries int) error {
    cfg := config.FromEnv()
    
    for attempt := 1; attempt <= maxRetries; attempt++ {
        fmt.Printf("\n🔄 Test run attempt %d/%d\n", attempt, maxRetries)
        
        tester, _ := api.New(cfg)
        tests, _ := tester.LoadTests("")
        results := tester.RunTests(tests)
        tester.Close()
        
        if results.FailCount == 0 {
            fmt.Println("✅ All tests passed!")
            return nil
        }
        
        if attempt < maxRetries {
            fmt.Printf("⏳ Waiting 10s before retry...\n")
            time.Sleep(10 * time.Second)
        }
    }
    
    return fmt.Errorf("tests failed after %d attempts", maxRetries)
}

func main() {
    if err := runTestsWithRetry(3); err != nil {
        fmt.Printf("❌ %v\n", err)
        os.Exit(1)
    }
}
```

## Configuration Best Practices

### Environment-Based Setup

```go
// config.go
package main

import (
    "os"
    "time"
    "github.com/bostud/go-api-tester/config"
)

func GetConfig() *config.Config {
    env := os.Getenv("ENV")
    if env == "" {
        env = "development"
    }
    
    switch env {
    case "production":
        return &config.Config{
            TestsDir:    os.Getenv("TESTS_DIR_PROD"),
            HTTPTimeout: 60 * time.Second,
            BaseURL:     os.Getenv("API_URL_PROD"),
            LogLevel:    config.LogLevelWarn,
        }
    
    case "staging":
        return &config.Config{
            TestsDir:    os.Getenv("TESTS_DIR_STAGING"),
            HTTPTimeout: 45 * time.Second,
            BaseURL:     os.Getenv("API_URL_STAGING"),
            LogLevel:    config.LogLevelInfo,
        }
    
    default: // development
        return &config.Config{
            TestsDir:    "./tests",
            HTTPTimeout: 30 * time.Second,
            BaseURL:     "http://localhost:8080",
            LogLevel:    config.LogLevelDebug,
        }
    }
}
```

## Summary

`go-api-tester` can be easily integrated into your Go projects as:

1. **Standalone CLI tool** - Use as provided
2. **Library in tests** - Embed in Go test suites
3. **CI/CD automation** - Run in pipelines
4. **Custom applications** - Use the public API
5. **Docker containers** - Package as container

The clean API and environment-based configuration make it flexible for any integration scenario.
