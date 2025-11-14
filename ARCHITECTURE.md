# Architecture & Design

## Overview

`go-api-tester` has been refactored into a **library-first** Go project with a clean separation of concerns, environment-based configuration, and a thin CLI wrapper.

## Design Principles

1. **Library-First**: Core functionality is in the `api` package for easy integration
2. **Configuration Externalization**: All settings via environment variables
3. **Clean Imports**: Public API clearly separated from internal implementation
4. **Thread-Safe**: Proper use of mutexes for concurrent test execution
5. **Testable**: Dependency-injected components for easy testing

## Package Structure

### 🔓 Public Packages

#### `api` - Public Library Interface
**Exports**: `Tester`

The main entry point for library users. Provides a clean, high-level API:

```go
// Create a tester
tester, err := api.New(config.FromEnv())

// Load and run tests
tests, err := tester.LoadTests("./tests")
results := tester.RunTests(tests)
```

**Key Types**:
- `Tester` - Main API for test execution

**Key Functions**:
- `New()` - Initialize with configuration
- `LoadTests()` - Load test files from directory
- `RunTests()` - Execute all tests and return results
- `Close()` - Cleanup resources

#### `config` - Configuration Management
**Exports**: `Config`, `LogLevel`

Handles all environment variable configuration with sensible defaults:

```go
cfg := config.FromEnv()
```

**Environment Variables**:
- `GO_API_TESTER_TESTS_DIR` - Test directory (default: `./tests`)
- `GO_API_TESTER_TIMEOUT` - HTTP timeout (default: `30s`)
- `GO_API_TESTER_BASE_URL` - Base URL prefix (default: empty)
- `GO_API_TESTER_LOG_LEVEL` - Log level (default: `info`)

**Key Types**:
- `Config` - Configuration holder
- `LogLevel` - Logging verbosity enum

### 🔒 Internal Packages

#### `internal/models.go` - Data Structures
Core domain types not meant for direct client use:

```go
// Test definition from YAML
type TestCase struct { ... }

// YAML file structure
type TestSuiteFile struct { ... }

// Expected test result
type ExpectedResult struct { ... }

// Test execution state manager
type TestRunner struct { ... }

// Results summary
type Results struct { ... }
```

#### `internal/loader.go` - YAML Loading
Responsible for parsing test files:

```go
// Walk directory and load all YAML files
LoadTestsFromDirectory(dir string) ([]TestCase, error)
```

#### `internal/executor.go` - Execution Planning & Orchestration
Builds and executes test stages:

```go
// Topological sort - creates execution stages
BuildExecutionStages(tests []TestCase) ([][]TestCase, error)

// Execute stages sequentially with parallel test execution within stages
ExecuteStages(stages [][]TestCase, runner *TestRunner)
```

**Algorithm**: Kahn's algorithm for topological sort to detect cycles and plan parallel execution.

#### `internal/runner.go` - Individual Test Execution
Handles HTTP request/response and test assertion:

```go
// Execute a single test (as goroutine)
(r *TestRunner) RunTest(test TestCase, wg *sync.WaitGroup)

// Prepare HTTP request from test case
PrepareRequest(test *TestCase) (*http.Request, error)

// Store response values in execution context
StoreResponseValues(resp *http.Response, body []byte, ...)
```

**Thread Safety**: Uses `stateMutex` to protect shared execution context and failure tracking.

#### `internal/templates.go` - Template Resolution
Handles `{{variable}}` substitution:

```go
// Resolve all templates in a test case
ResolveTemplates(test *TestCase, contexts map[string]map[string]interface{}) error

// Generic template resolution
ResolveString(s string, contextName string, contexts map[string]map[string]interface{}) (string, error)

// Get value from execution context
GetContextValue(contextName, key string, contexts map[string]map[string]interface{}) (string, error)
```

**Features**:
- Supports nested maps and slices
- Context-aware variable resolution
- Dot notation for nested access

### 📝 CLI Entry Point

#### `main.go` - Command Line Interface
Thin wrapper that uses the library:

```go
// 1. Load config from environment + flags
cfg := config.FromEnv()

// 2. Create tester
tester, err := api.New(cfg)

// 3. Load and run tests
tests, err := tester.LoadTests(cfg.TestsDir)
results := tester.RunTests(tests)

// 4. Exit with appropriate code
os.Exit(exitCode)
```

## Execution Flow

```
┌─────────────────────────────────────────┐
│         Load Configuration              │
│  (Environment Variables + CLI Flags)    │
└──────────────────┬──────────────────────┘
                   │
┌──────────────────▼──────────────────────┐
│    Create API Tester Instance           │
│  (Initialize HTTP Client, Load Config)  │
└──────────────────┬──────────────────────┘
                   │
┌──────────────────▼──────────────────────┐
│     Load Test Files from Directory      │
│  (Parse all YAML files, Validate)       │
└──────────────────┬──────────────────────┘
                   │
┌──────────────────▼──────────────────────┐
│    Build Execution Stages               │
│  (Topological Sort for Dependencies)    │
└──────────────────┬──────────────────────┘
                   │
         ┌─────────┴─────────┐
         │                   │
    ┌────▼──────┐       ┌────▼──────┐
    │ Stage 1   │       │ Stage N   │
    │ (Parallel)├──────▶│ (Parallel)│
    └───────────┘       └───────────┘
         │                   │
    ┌────▼──────────────────▼────┐
    │  Execute Each Test         │
    │  (Run Request, Validate)   │
    │  (Store Results, Lock)     │
    └────┬──────────────────┬────┘
         │                  │
    ┌────▼────┐      ┌──────▼─────┐
    │  Pass   │      │  Fail/Skip │
    │ Counter │      │  Tracking   │
    └────┬────┘      └──────┬─────┘
         │                  │
    └────┴──────┬───────────┘
               │
    ┌──────────▼────────────┐
    │ Print Test Summary    │
    │ (Pass/Fail/Skip)      │
    └──────────┬────────────┘
               │
    ┌──────────▼────────────┐
    │ Exit with Status      │
    │ (0 = all pass)        │
    └───────────────────────┘
```

## Concurrency Model

### Thread Safety

1. **Execution Context**: Protected by `stateMutex`
   - `executionContexts`: Stores variables between tests
   - `failedTests`: Tracks failed/skipped tests
   - Counters: `PassCount`, `FailCount`, `SkipCount`

2. **Critical Sections**:
   - **Locked**: Dependency checks, template resolution, storing results
   - **Unlocked**: HTTP requests, response body reading

3. **Goroutines**: Tests in each stage spawn as separate goroutines
   - Within-stage tests run in parallel
   - Between-stage synchronization via `sync.WaitGroup`

### Design Pattern

```go
// LOCKED: Check preconditions
mutex.Lock()
if dependencyFailed {
    return
}
resolveTemplates(...)
mutex.Unlock()

// UNLOCKED: Expensive I/O
httpResponse := executeRequest(...)

// LOCKED: Update shared state
mutex.Lock()
updateCounters(...)
storeResults(...)
mutex.Unlock()
```

## Dependency Management

### Test Dependencies

- Tests declare dependencies via `depends_on` field
- Circular dependencies are detected via topological sort
- Failed tests automatically skip dependents

### Library Dependencies

```
gopkg.in/yaml.v3
```

Single external dependency for YAML parsing.

## Configuration Architecture

### Environment Variables

```
GO_API_TESTER_TESTS_DIR
    ↓
config.FromEnv()
    ↓
config.Config (with defaults)
    ↓
api.New(cfg)
    ↓
api.Tester (ready to use)
```

### Precedence

1. Environment variables (highest priority)
2. CLI flags (override env for specific values)
3. Defaults (fallback)

## Error Handling Strategy

1. **Loading Phase**: Fail fast with descriptive errors
2. **Execution Phase**: Record failures, continue with dependent skip
3. **Reporting**: Include failed test names in results

## Extensibility Points

1. **Config Package**: Can add `FromFile()` for YAML configuration
2. **Tester Package**: Can add custom assertions beyond status codes
3. **Runner Package**: Can add request/response hooks
4. **Templates Package**: Can enhance resolver with built-in functions

## Migration from Monolith

### Old Structure
- Single `main.go` with all logic
- Hardcoded client configuration
- Direct test execution
- Mixed concerns (loading, execution, reporting)

### New Structure
- `api/tester.go`: Public library interface
- `config/config.go`: Externalized configuration
- `internal/*`: Separated concerns
- `main.go`: Thin CLI wrapper

### Backward Compatibility

The CLI interface remains compatible:
```bash
./go-api-tester              # Uses defaults
./go-api-tester -dir ./my-tests  # Override via flag
GO_API_TESTER_TESTS_DIR=./tests ./go-api-tester  # Use env var
```

## Testing Strategy

### Unit Testing Opportunities

1. **config**: Test env var parsing with various formats
2. **loader**: Test YAML parsing with different structures
3. **executor**: Test topological sort with complex dependencies
4. **templates**: Test regex resolution with nested variables
5. **runner**: Test HTTP request preparation

### Integration Testing

1. End-to-end test with sample YAML files
2. Dependency resolution and ordering
3. Concurrent execution with shared context
4. Error handling and reporting

## Performance Considerations

1. **Parallel Execution**: Tests without dependencies run simultaneously
2. **Lock Contention**: Minimized by unlocking during I/O operations
3. **Memory**: Context map grows with stored response data
4. **Network**: HTTP client timeout prevents hanging requests

## Security Considerations

1. **Template Injection**: Only resolves `{{variable}}` patterns, no code execution
2. **File Access**: Loads from specified directory only
3. **HTTP**: Respects request timeouts, no automatic redirects
4. **Logging**: Can be controlled via `GO_API_TESTER_LOG_LEVEL`
