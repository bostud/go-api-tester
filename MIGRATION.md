# Migration Guide

## Overview

This document guides existing users through the refactoring from a monolithic CLI tool to a reusable Go library.

## What Changed

### ✅ Backward Compatible Changes

1. **CLI Behavior**: The command-line interface remains the same
   ```bash
   ./go-api-tester                    # Still works
   ./go-api-tester -dir ./my-tests    # Still works
   ```

2. **Test File Format**: YAML structure unchanged
   ```yaml
   tests:
     - test_unique_name: "my_test"
       name: "Test name"
       # ... all other fields unchanged
   ```

3. **Default Directories**: `./tests` still the default

### ⚠️ Non-Breaking Changes

1. **New Environment Variables**: Added for configuration
   - `GO_API_TESTER_TIMEOUT`
   - `GO_API_TESTER_BASE_URL`
   - `GO_API_TESTER_LOG_LEVEL`

2. **New Go Module Name**: Changed from `main` to `github.com/bostud/go-api-tester`
   - Only matters if you were importing it (unlikely with old monolithic structure)

## Migration Steps

### Step 1: Rebuild Binary

```bash
# Clone or pull latest changes
git pull origin main

# Rebuild
go build -o go-api-tester

# Test it works
./go-api-tester
```

### Step 2: (Optional) Use as a Library

If you want to use it in another Go project:

```go
package main

import (
    "log"
    "github.com/bostud/go-api-tester/api"
    "github.com/bostud/go-api-tester/config"
)

func main() {
    cfg := config.FromEnv()
    tester, err := api.New(cfg)
    if err != nil {
        log.Fatal(err)
    }
    
    tests, err := tester.LoadTests("./tests")
    if err != nil {
        log.Fatal(err)
    }
    
    results := tester.RunTests(tests)
    
    if results.FailCount > 0 {
        log.Fatalf("Tests failed")
    }
}
```

Then add to your `go.mod`:
```
require github.com/bostud/go-api-tester v0.1.0
```

### Step 3: (Optional) Use New Configuration

The old behavior is preserved with defaults. To use new features:

```bash
# Use environment variables
export GO_API_TESTER_TIMEOUT=60
export GO_API_TESTER_LOG_LEVEL=debug

./go-api-tester
```

## Comparison: Old vs New

### Old Way (Still Works)

```bash
./go-api-tester -dir ./tests
```

Executable contained all logic.

### New Way (Also Works + More Options)

```bash
# Via CLI flag
./go-api-tester -dir ./tests

# Via environment variable
GO_API_TESTER_TESTS_DIR=./tests ./go-api-tester

# As a library
import "github.com/bostud/go-api-tester/api"
tester, _ := api.New(config.FromEnv())
```

## Code Structure Changes

### Old Structure
```
main.go (1000+ lines)
├── Type definitions
├── TestRunner logic
├── Test loading
├── Template resolution
├── HTTP execution
├── main() function
└── Helper functions
```

### New Structure
```
api/
├── tester.go (Public API)
config/
├── config.go (Environment configuration)
internal/
├── models.go (Types)
├── loader.go (YAML loading)
├── executor.go (Stage execution)
├── runner.go (HTTP execution)
├── templates.go (Template resolution)
main.go (Thin CLI wrapper)
```

## Breaking Changes

**None!** All existing functionality is preserved.

## Testing Your Migration

```bash
# 1. Verify CLI still works
./go-api-tester -dir ./tests

# 2. Check all tests pass
./go-api-tester && echo "✅ All tests passed"

# 3. Try with environment variable
GO_API_TESTER_TIMEOUT=60s ./go-api-tester

# 4. (If using as library) Run your integration code
go test ./your-project/...
```

## FAQ

### Q: Do I need to change my test files?
**A:** No, YAML test format is unchanged. All existing tests work as-is.

### Q: Can I still use it as a CLI tool?
**A:** Yes, the CLI interface is identical. The `-dir` flag still works.

### Q: What if I want to use it in my Go project?
**A:** Add it to your `go.mod` and import the `api` package. See examples in README.md.

### Q: How do I set timeouts now?
**A:** Via the new `GO_API_TESTER_TIMEOUT` environment variable:
```bash
export GO_API_TESTER_TIMEOUT=60s    # Duration format
export GO_API_TESTER_TIMEOUT=60     # Seconds format
```

### Q: What about custom logging?
**A:** Use `GO_API_TESTER_LOG_LEVEL`:
```bash
export GO_API_TESTER_LOG_LEVEL=debug
./go-api-tester
```

### Q: Is there a base URL prefix feature?
**A:** Yes, use `GO_API_TESTER_BASE_URL`:
```bash
export GO_API_TESTER_BASE_URL=https://api.example.com
# Tests will use this as base URL
```

### Q: Can I customize HTTP client settings beyond timeout?
**A:** Currently timeout only. Future versions may add more configuration options. As a library, you can pass a custom HTTP client in future versions.

### Q: Where are the internal packages? Can I use them?
**A:** Internal packages are in `internal/` and are for library maintainers. Use only the `api` and `config` packages for stability.

### Q: What if I find bugs in the refactored code?
**A:** Please report issues with test cases showing the problem. All functionality should match the old version.

## Rollback Instructions

If you need to revert to the old monolithic version:

```bash
git checkout HEAD~1  # Or specific commit
go build -o go-api-tester
```

But we don't expect this to be necessary since the interface is identical!

## Getting Help

1. Check the README.md for usage examples
2. Review ARCHITECTURE.md for design details
3. Check existing tests in `tests/` directory
4. Open an issue on GitHub with reproduction steps
