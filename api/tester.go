package api

import (
	"fmt"
	"net/http"

	"github.com/bostud/go-api-tester/config"
	"github.com/bostud/go-api-tester/internal"
)

// Tester is the public API for the go-api-tester library
type Tester struct {
	cfg           *config.Config
	client        *http.Client
	aliasResolver *config.AliasResolver
}

// New creates a new Tester instance with the provided configuration
func New(cfg *config.Config) (*Tester, error) {
	if cfg == nil {
		cfg = config.FromEnv()
	}

	client := &http.Client{Timeout: cfg.HTTPTimeout}

	// Create alias resolver (will load from env vars)
	aliasResolver := config.NewAliasResolver(nil)
	_ = aliasResolver.LoadFromEnv() // Load from environment variables

	return &Tester{
		cfg:           cfg,
		client:        client,
		aliasResolver: aliasResolver,
	}, nil
}

// LoadAliasesFromFile loads URL aliases from a YAML file
// Format: aliases.yaml with structure:
// aliases:
//   - name: users
//     url: https://api.example.com/users
func (t *Tester) LoadAliasesFromFile(filePath string) error {
	if filePath == "" {
		return nil
	}
	return t.aliasResolver.LoadFromFile(filePath)
}

// AddAlias adds a URL alias for use in tests
// Example: tester.AddAlias("users", "https://api.example.com/users")
func (t *Tester) AddAlias(name, url string) {
	t.aliasResolver.AddAlias(name, url)
}

// GetAliases returns all configured URL aliases
func (t *Tester) GetAliases() map[string]string {
	return t.aliasResolver.GetAllAliases()
}

// LoadTests loads all test cases from the configured tests directory
func (t *Tester) LoadTests(dir string) ([]internal.TestCase, error) {
	if dir == "" {
		dir = t.cfg.TestsDir
	}

	tests, err := internal.LoadTestsFromDirectory(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to load tests from %s: %w", dir, err)
	}

	if len(tests) == 0 {
		return nil, fmt.Errorf("no tests found in %s", dir)
	}

	fmt.Printf("✅ Loaded %d tests from %s\n", len(tests), dir)
	return tests, nil
}

// RunTests executes all provided test cases and returns results
func (t *Tester) RunTests(tests []internal.TestCase) *internal.Results {
	if len(tests) == 0 {
		fmt.Println("⚠️  No tests to run")
		return &internal.Results{
			TotalTests: 0,
		}
	}

	// 1. Build execution stages (topological sort for dependencies)
	stages, err := internal.BuildExecutionStages(tests)
	if err != nil {
		fmt.Printf("🔴 Error building execution plan: %v\n", err)
		return &internal.Results{
			TotalTests: len(tests),
			FailCount:  len(tests),
		}
	}

	// 2. Create runner
	runner := internal.NewTestRunnerWithAliases(t.client, t.aliasResolver)

	// 3. Execute stages
	fmt.Println("\n--- 🚀 Starting API Test Suite ---")
	internal.ExecuteStages(stages, runner)

	// 4. Get results
	results := runner.GetResults(len(tests))

	// 5. Print summary
	t.printSummary(results)

	return results
}

// printSummary prints a formatted test summary
func (t *Tester) printSummary(results *internal.Results) {
	fmt.Println("\n--- 🏁 Test Summary ---")
	fmt.Printf("Total Tests: %d\n", results.TotalTests)
	fmt.Printf("🟢 Passed: %d\n", results.PassCount)
	fmt.Printf("🔴 Failed: %d\n", results.FailCount)
	fmt.Printf("🟡 Skipped: %d\n", results.SkipCount)
	fmt.Println("--------------------")
}

// Close closes the tester and releases resources
func (t *Tester) Close() {
	// HTTP client has no resources that need explicit closing
	// but keeping this method for future extensibility
}
