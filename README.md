# go-api-tester

A lightweight, configurable Go library for testing REST APIs with YAML test definitions, parallel execution, and dependency management.

## Features

✨ **Library-First Design** - Install as a dependency in your Go projects  
⚡ **Parallel Execution** - Tests without dependencies run concurrently  
🔗 **Dependency Management** - Define test dependencies via `depends_on`  
📝 **YAML-Based Tests** - Simple, readable test definitions  
🎯 **Template Resolution** - Share data between tests using `{{variable}}` syntax  
⚙️ **Environment Configuration** - All settings configurable via environment variables  
🔐 **Type-Safe** - Full Go type safety with clear public APIs  

## Installation

```bash
go get github.com/bostud/go-api-tester
```

## Quick Start

### As a Library

```go
package main

import (
    "log"
    "github.com/bostud/go-api-tester/api"
    "github.com/bostud/go-api-tester/config"
)

func main() {
    // Load configuration from environment variables
    cfg := config.FromEnv()
    
    // Create a new tester
    tester, err := api.New(cfg)
    if err != nil {
        log.Fatal(err)
    }
    defer tester.Close()
    
    // Load and run tests
    tests, err := tester.LoadTests("./tests")
    if err != nil {
        log.Fatal(err)
    }
    
    results := tester.RunTests(tests)
    
    if results.FailCount > 0 {
        log.Fatalf("Tests failed: %d failures", results.FailCount)
    }
}
```

### As a CLI

```bash
# Using default configuration
./go-api-tester

# Override tests directory
./go-api-tester -dir ./my-tests

# Using environment variables
GO_API_TESTER_TESTS_DIR=./tests \
GO_API_TESTER_TIMEOUT=60s \
GO_API_TESTER_LOG_LEVEL=debug \
./go-api-tester
```

## Configuration

Configuration is managed via environment variables. All settings have sensible defaults:

| Environment Variable | Default | Description |
|---|---|---|
| `GO_API_TESTER_TESTS_DIR` | `./tests` | Directory containing YAML test files |
| `GO_API_TESTER_TIMEOUT` | `30s` | HTTP request timeout (seconds or duration string) |
| `GO_API_TESTER_BASE_URL` | `` | Optional base URL for all test requests |
| `GO_API_TESTER_LOG_LEVEL` | `info` | Logging level: `debug`, `info`, `warn`, `error` |

### Usage Examples

```bash
# Change tests directory
export GO_API_TESTER_TESTS_DIR=/path/to/tests

# Set custom timeout (60 seconds)
export GO_API_TESTER_TIMEOUT=60

# Use duration format
export GO_API_TESTER_TIMEOUT=1m30s

# Set base URL
export GO_API_TESTER_BASE_URL=https://api.example.com
```

## Test File Format

Create YAML files in your tests directory:

```yaml
tests:
  - test_unique_name: "test_create_user"
    name: "Create a new user"
    api_address: "http://localhost:8080/api/users"
    method: "POST"
    context_name: "main"
    payload:
      name: "John Doe"
      email: "john@example.com"
    expected_result:
      status_code: 201
    store_response:
      user_id: "body.id"
      token: "headers.X-Auth-Token"

  - test_unique_name: "test_get_user"
    name: "Get the created user"
    api_address: "http://localhost:8080/api/users/{{main.user_id}}"
    method: "GET"
    depends_on:
      - "test_create_user"
    expected_result:
      status_code: 200
```

## Test Case Structure

Each test case is defined with the following fields:

### Required Fields

- **test_unique_name** (string): Unique identifier for the test
- **name** (string): Human-readable test name
- **api_address** (string): API endpoint URL (supports templates)
- **method** (string): HTTP method (GET, POST, PUT, DELETE, etc.)
- **expected_result** (object):
  - **status_code** (int): Expected HTTP status code

### Optional Fields

- **context_name** (string): Named context for test data isolation (default: "main")
- **depends_on** (array): List of test unique names that must pass first
- **payload** (object): JSON request body
- **query_params** (map): URL query parameters
- **store_response** (map): Extract and store response data for later tests

### Template Variables

Use `{{variable}}` syntax to reference stored values:

```yaml
api_address: "http://api.example.com/users/{{main.user_id}}/posts"
```

Reference specific contexts:

```yaml
api_address: "http://api.example.com/data/{{auth.token}}"
```

### Store Response

Extract values from responses to use in subsequent tests:

```yaml
store_response:
  user_id: "body.id"              # Extract from JSON body
  user_name: "body.user.name"     # Nested JSON path
  auth_token: "headers.X-Token"   # Extract header value
  status: "status_code"           # HTTP status code
```

## Execution Flow

1. **Load Tests**: All YAML files from the tests directory are loaded
2. **Validate**: Tests are checked for required fields and dependency validity
3. **Plan**: Topological sort creates execution stages (tests without dependencies in stage 1, etc.)
4. **Execute**: 
   - Stages execute sequentially
   - Tests within a stage run in parallel
   - Failed tests skip dependent tests
5. **Report**: Summary shows pass/fail/skip counts

## API Reference

### config.Config

```go
type Config struct {
    TestsDir    string        // Directory containing YAML test files
    HTTPTimeout time.Duration // Timeout for HTTP requests
    BaseURL     string        // Optional base URL for all tests
    LogLevel    LogLevel      // Logging verbosity level
}

func FromEnv() *Config              // Create config from environment variables
func (c *Config) IsDebug() bool     // Check if debug logging is enabled
```

### api.Tester

```go
type Tester struct { /* unexported */ }

func New(cfg *config.Config) (*Tester, error)
func (t *Tester) LoadTests(dir string) ([]TestCase, error)
func (t *Tester) RunTests(tests []TestCase) *Results
func (t *Tester) Close()
```

### internal.Results

```go
type Results struct {
    PassCount   int
    FailCount   int
    SkipCount   int
    FailedTests map[string]error
    TotalTests  int
}
```

## Project Structure

```
go-api-tester/
├── api/
│   └── tester.go              # Public library interface
├── config/
│   └── config.go              # Configuration via environment variables
├── internal/
│   ├── models.go              # Data structures
│   ├── runner.go              # Test execution logic
│   ├── loader.go              # YAML loading
│   ├── executor.go            # Stage execution
│   └── templates.go           # Template resolution
├── tests/
│   ├── post.yaml
│   └── user.yaml
├── main.go                    # CLI entry point
├── go.mod
├── go.sum
├── LICENSE
└── README.md
```

## Example Workflow

```yaml
# tests/auth.yaml
tests:
  - test_unique_name: "login"
    name: "Login and get token"
    api_address: "http://localhost:3000/auth/login"
    method: "POST"
    payload:
      username: "testuser"
      password: "password123"
    expected_result:
      status_code: 200
    store_response:
      token: "body.token"
      user_id: "body.userId"

  - test_unique_name: "create_post"
    name: "Create a post with auth token"
    api_address: "http://localhost:3000/posts"
    method: "POST"
    depends_on:
      - "login"
    query_params:
      token: "{{main.token}}"
    payload:
      title: "My Post"
      content: "Hello world"
    expected_result:
      status_code: 201
    store_response:
      post_id: "body.id"

  - test_unique_name: "get_post"
    name: "Retrieve the created post"
    api_address: "http://localhost:3000/posts/{{main.post_id}}"
    method: "GET"
    depends_on:
      - "create_post"
    query_params:
      token: "{{main.token}}"
    expected_result:
      status_code: 200
```

Run with:
```bash
GO_API_TESTER_TESTS_DIR=./tests ./go-api-tester
```

Output:
```
✅ Loaded 3 tests from ./tests

--- 🚀 Starting API Test Suite ---

--- Executing Stage 1 with 1 parallel tests ---
[STARTING] Login and get token (login)
Request: POST http://localhost:3000/auth/login
🟢 [PASS] Login and get token
--- Stage Complete ---

--- Executing Stage 2 with 1 parallel tests ---
[STARTING] Create a post with auth token (create_post)
Request: POST http://localhost:3000/posts?token=...
🟢 [PASS] Create a post with auth token
--- Stage Complete ---

--- Executing Stage 3 with 1 parallel tests ---
[STARTING] Retrieve the created post (get_post)
Request: GET http://localhost:3000/posts/123?token=...
🟢 [PASS] Retrieve the created post
--- Stage Complete ---

--- 🏁 Test Summary ---
Total Tests: 3
🟢 Passed: 3
🔴 Failed: 0
🟡 Skipped: 0
--------------------
```

## Development

### Build

```bash
go build -o go-api-tester
```

### Run

```bash
./go-api-tester -dir ./tests
```

### Dependencies

- `gopkg.in/yaml.v3` - YAML parsing

## License

See LICENSE file for details

## Contributing

Pull requests are welcome! Please ensure:
- Code builds without errors
- Tests pass
- New features include documentation
