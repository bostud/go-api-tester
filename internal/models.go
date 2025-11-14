package internal

import (
	"net/http"
	"sync"

	"github.com/bostud/go-api-tester/config"
)

// --- YAML Test Structure ---

// TestSuiteFile represents a YAML test file structure
type TestSuiteFile struct {
	Tests []TestCase `yaml:"tests"`
}

// TestCase represents a single API test
type TestCase struct {
	TestUniqueName string            `yaml:"test_unique_name"`
	DependsOn      []string          `yaml:"depends_on,omitempty"`
	ContextName    string            `yaml:"context_name,omitempty"`
	Name           string            `yaml:"name"`
	Address        string            `yaml:"api_address"` // Can be URL or @alias
	Method         string            `yaml:"method"`
	Payload        any               `yaml:"payload,omitempty"`
	QueryParams    map[string]string `yaml:"query_params,omitempty"`
	Expected       ExpectedResult    `yaml:"expected_result"`
	StoreResponse  map[string]string `yaml:"store_response,omitempty"`
}

// ExpectedResult represents the expected test outcome
type ExpectedResult struct {
	StatusCode int `yaml:"status_code"`
}

// --- Test Execution State ---

// TestRunner manages all test execution state and concurrency
type TestRunner struct {
	client        *http.Client
	aliasResolver *config.AliasResolver

	// stateMutex protects all shared maps and counters
	stateMutex sync.Mutex

	// executionContexts stores variables [contextName][varName] -> value
	executionContexts map[string]map[string]interface{}

	// failedTests tracks which tests have failed or been skipped
	failedTests map[string]error

	// Counters for the final summary
	PassCount int
	FailCount int
	SkipCount int
}

// Results holds the outcome of a test run
type Results struct {
	PassCount   int
	FailCount   int
	SkipCount   int
	FailedTests map[string]error
	TotalTests  int
}

// NewTestRunner initializes a new TestRunner with an HTTP client
func NewTestRunner(client *http.Client) *TestRunner {
	return &TestRunner{
		client:            client,
		aliasResolver:     nil,
		executionContexts: make(map[string]map[string]interface{}),
		failedTests:       make(map[string]error),
	}
}

// NewTestRunnerWithAliases initializes a TestRunner with alias resolver support
func NewTestRunnerWithAliases(client *http.Client, aliasResolver *config.AliasResolver) *TestRunner {
	return &TestRunner{
		client:            client,
		aliasResolver:     aliasResolver,
		executionContexts: make(map[string]map[string]interface{}),
		failedTests:       make(map[string]error),
	}
}

// GetResults returns a Results struct from the runner's current state
func (r *TestRunner) GetResults(totalTests int) *Results {
	r.stateMutex.Lock()
	defer r.stateMutex.Unlock()

	return &Results{
		PassCount:   r.PassCount,
		FailCount:   r.FailCount,
		SkipCount:   r.SkipCount,
		FailedTests: r.failedTests,
		TotalTests:  totalTests,
	}
}
