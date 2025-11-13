package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// --- Structs to match our YAML file ---

type TestSuiteFile struct {
	Tests []TestCase `yaml:"tests"`
}

type TestCase struct {
	TestUniqueName string   `yaml:"test_unique_name"`
	DependsOn      []string `yaml:"depends_on,omitempty"`
	ContextName    string   `yaml:"context_name,omitempty"`
	Name           string   `yaml:"name"`
	Address        string   `yaml:"api_address"`
	Method         string   `yaml:"method"`
	Payload        any      `yaml:"payload,omitempty"` // Use 'any' for flexibility
	QueryParams    map[string]string      `yaml:"query_params,omitempty"`
	Expected       ExpectedResult         `yaml:"expected_result"`
	StoreResponse  map[string]string `yaml:"store_response,omitempty"`
}

type ExpectedResult struct {
	StatusCode int `yaml:"status_code"`
}

// --- TestRunner manages all state and concurrency ---

type TestRunner struct {
	client *http.Client
	// stateMutex protects all shared maps and counters
	stateMutex sync.Mutex
	// executionContexts stores variables [contextName][varName] -> value
	executionContexts map[string]map[string]interface{}
	// failedTests tracks which tests have failed or been skipped
	failedTests map[string]error
	// Counters for the final summary
	passCount int
	failCount int
	skipCount int
}

// NewTestRunner initializes a new TestRunner
func NewTestRunner() *TestRunner {
	return &TestRunner{
		client: &http.Client{Timeout: 30 * time.Second},
		executionContexts: make(map[string]map[string]interface{}),
		failedTests:      make(map[string]error),
	}
}

// --- Main Execution ---

func main() {
	// Allow user to specify tests directory
	testsDir := flag.String("dir", "./tests", "Directory containing YAML test files")
	flag.Parse()

	// 1. Load all tests from all files
	allTests, err := loadTestsFromDirectory(*testsDir)
	if err != nil {
		log.Fatalf("Error loading tests: %v", err)
	}
	fmt.Printf("Loaded %d tests from directory %s\n", len(allTests), *testsDir)

	// 2. Build Execution Stages (the "queues")
	stages, err := buildExecutionStages(allTests)
	if err != nil {
		log.Fatalf("Error building execution plan: %v", err)
	}

	runner := NewTestRunner()

	// 3. Execute stages sequentially, but tests within a stage run in parallel
	fmt.Println("\n--- 🚀 Starting API Test Suite ---")
	for i, stage := range stages {
		fmt.Printf("\n--- Executing Stage %d with %d parallel tests ---\n", i+1, len(stage))
		var wg sync.WaitGroup
		wg.Add(len(stage))

		for _, test := range stage {
			// Must pass 'test' as a parameter to the goroutine
			// to avoid loop variable capture issues.
			go runner.runTest(test, &wg)
		}
		
		// Wait for all goroutines in this stage to finish
		wg.Wait()
		fmt.Println("--- Stage Complete ---")
	}

	// 4. Print Summary
	fmt.Println("\n--- 🏁 Test Summary ---")
	fmt.Printf("Total Tests: %d\n", len(allTests))
	fmt.Printf("🟢 Passed: %d\n", runner.passCount)
	fmt.Printf("🔴 Failed: %d\n", runner.failCount)
	fmt.Printf("🟡 Skipped: %d\n", runner.skipCount)
	fmt.Println("--------------------")

	if runner.failCount > 0 {
		os.Exit(1)
	}
}

// --- Test Loading and Planning ---

// loadTestsFromDirectory walks a directory and parses all .yaml/.yml files
func loadTestsFromDirectory(dir string) ([]TestCase, error) {
	var allTests []TestCase
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && (strings.HasSuffix(info.Name(), ".yaml") || strings.HasSuffix(info.Name(), ".yml")) {
			yamlFile, err := os.ReadFile(path)
			if err != nil {
				log.Printf("WARN: Could not read file %s: %v", path, err)
				return nil // Continue walking
			}

			var suiteFile TestSuiteFile
			err = yaml.Unmarshal(yamlFile, &suiteFile)
			if err != nil {
				log.Printf("WARN: Could not parse YAML file %s: %v", path, err)
				return nil // Continue walking
			}
			allTests = append(allTests, suiteFile.Tests...)
		}
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("error walking test directory: %w", err)
	}
	return allTests, nil
}

// buildExecutionStages performs a topological sort to create parallel "stages"
func buildExecutionStages(tests []TestCase) ([][]TestCase, error) {
	testMap := make(map[string]TestCase)
	inDegree := make(map[string]int)
	adjList := make(map[string][]string)

	for _, test := range tests {
		if test.TestUniqueName == "" {
			return nil, fmt.Errorf("test '%s' is missing required 'test_unique_name'", test.Name)
		}
		if _, ok := testMap[test.TestUniqueName]; ok {
			return nil, fmt.Errorf("duplicate 'test_unique_name' found: %s", test.TestUniqueName)
		}
		testMap[test.TestUniqueName] = test
		inDegree[test.TestUniqueName] = 0
		adjList[test.TestUniqueName] = []string{}
	}

	// Build graph
	for _, test := range tests {
		for _, depName := range test.DependsOn {
			if _, ok := testMap[depName]; !ok {
				return nil, fmt.Errorf("test '%s' has unknown dependency '%s'", test.TestUniqueName, depName)
			}
			adjList[depName] = append(adjList[depName], test.TestUniqueName)
			inDegree[test.TestUniqueName]++
		}
	}

	// Find initial stage (all tests with no dependencies)
	var queue []string
	for name, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, name)
		}
	}

	var stages [][]TestCase
	var processedCount int

	for len(queue) > 0 {
		var currentStageTests []TestCase
		var nextQueue []string
		
		// Add all tests in the current queue to the current stage
		for _, name := range queue {
			currentStageTests = append(currentStageTests, testMap[name])
			processedCount++

			// Process neighbors
			for _, neighbor := range adjList[name] {
				inDegree[neighbor]--
				if inDegree[neighbor] == 0 {
					nextQueue = append(nextQueue, neighbor)
				}
			}
		}

		stages = append(stages, currentStageTests)
		queue = nextQueue
	}

	if processedCount != len(testMap) {
		var cycleTests []string
		for name, degree := range inDegree {
			if degree > 0 { cycleTests = append(cycleTests, name) }
		}
		return nil, fmt.Errorf("cyclic dependency detected. Tests in cycle: %v", cycleTests)
	}

	return stages, nil
}

// --- Individual Test Execution ---

// runTest is executed as a goroutine. It manages its own state locking.
func (r *TestRunner) runTest(test TestCase, wg *sync.WaitGroup) {
	defer wg.Done()

	if test.ContextName == "" {
		test.ContextName = "main" // Default context
	}

	fmt.Printf("[STARTING] %s (%s)\n", test.Name, test.TestUniqueName)

	// --- LOCKED SECTION: Check dependencies and resolve templates ---
	r.stateMutex.Lock()
	// 1. Check dependencies
	var dependencyFailed bool
	var failedDepName string
	for _, depName := range test.DependsOn {
		if _, ok := r.failedTests[depName]; ok {
			dependencyFailed = true
			failedDepName = depName
			break
		}
	}

	if dependencyFailed {
		r.skipCount++
		r.failedTests[test.TestUniqueName] = fmt.Errorf("skipped, dep failed: %s", failedDepName)
		fmt.Printf("🟡 [SKIP] %s: Dependency '%s' failed.\n", test.Name, failedDepName)
		r.stateMutex.Unlock()
		return
	}

	// 2. Resolve templates
	if err := resolveTemplates(&test, r.executionContexts); err != nil {
		r.failCount++
		r.failedTests[test.TestUniqueName] = err
		fmt.Printf("🔴 [FAIL] %s: Error resolving templates: %v\n", test.Name, err)
		r.stateMutex.Unlock()
		return
	}
	r.stateMutex.Unlock()
	// --- END LOCKED SECTION ---

	// --- UNLOCKED SECTION: Prepare and run HTTP request ---
	// 3. Prepare request
	req, err := prepareRequest(&test)
	if err != nil {
		r.recordFailure(test.TestUniqueName, test.Name, "Error preparing request", err)
		return
	}

	// 4. Execute request
	resp, err := r.client.Do(req)
	if err != nil {
		r.recordFailure(test.TestUniqueName, test.Name, "Error executing request", err)
		return
	}
	defer resp.Body.Close()

	responseBody, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		r.recordFailure(test.TestUniqueName, test.Name, "Error reading response body", readErr)
		return
	}
	// --- END UNLOCKED SECTION ---

	// --- LOCKED SECTION: Store results and update stats ---
	r.stateMutex.Lock()
	defer r.stateMutex.Unlock()

	// 5. Store response values
	storeResponseValues(resp, responseBody, &test, r.executionContexts)

	// 6. Check results
	if resp.StatusCode != test.Expected.StatusCode {
		err := fmt.Errorf("expected status %d, got %d", test.Expected.StatusCode, resp.StatusCode)
		r.failCount++
		r.failedTests[test.TestUniqueName] = err
		fmt.Printf("🔴 [FAIL] %s: %v\n", test.Name, err)
		return
	}

	// 7. Pass
	r.passCount++
	fmt.Printf("🟢 [PASS] %s\n", test.Name)
}

// recordFailure is a helper to lock and record a failure
func (r *TestRunner) recordFailure(id, name, message string, err error) {
	r.stateMutex.Lock()
	defer r.stateMutex.Unlock()
	r.failCount++
	r.failedTests[id] = err
	fmt.Printf("🔴 [FAIL] %s: %s: %v\n", name, message, err)
}

// prepareRequest creates an *http.Request from a resolved TestCase
func prepareRequest(test *TestCase) (*http.Request, error) {
	// 1. Prepare payload
	var reqBody io.Reader = nil
	if test.Payload != nil {
		jsonData, err := json.Marshal(test.Payload)
		if err != nil {
			return nil, fmt.Errorf("error marshalling JSON payload: %w", err)
		}
		fmt.Printf("Payload: %s\n", string(jsonData))
		reqBody = bytes.NewBuffer(jsonData)
	}

	// 2. Prepare URL and Query Params
	fullURL, err := url.Parse(test.Address)
	if err != nil {
		return nil, fmt.Errorf("invalid API address: %w", err)
	}
	if test.QueryParams != nil {
		q := fullURL.Query()
		for key, val := range test.QueryParams {
			q.Add(key, val)
		}
		fullURL.RawQuery = q.Encode()
	}

	// 3. Create request
	method := strings.ToUpper(test.Method)
	req, err := http.NewRequest(method, fullURL.String(), reqBody)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}
	if test.Payload != nil {
		req.Header.Set("Content-Type", "application/json; charset=UTF-8")
	}

	fmt.Printf("Request: %s %s\n", method, fullURL.String())
	return req, nil
}

// --- Context and Template Engine (Unchanged from before) ---
// (These helpers are now passed the context map instead of using a global)

var templateRegex = regexp.MustCompile(`\{\{([a-zA-Z0-9_.-]+)\}\}`)

func resolveTemplates(test *TestCase, contexts map[string]map[string]interface{}) error {
	var err error
	resolver := func(s string) (string, error) {
		return resolveString(s, test.ContextName, contexts)
	}

	test.Address, err = resolver(test.Address)
	if err != nil { return fmt.Errorf("address: %w", err) }

	for k, v := range test.QueryParams {
		test.QueryParams[k], err = resolver(v)
		if err != nil { return fmt.Errorf("query param %s: %w", k, err) }
	}

	if test.Payload != nil {
		if err := resolveAny(test.Payload, test.ContextName, contexts); err != nil {
			return fmt.Errorf("payload: %w", err)
		}
	}
	return nil
}

func resolveAny(data any, contextName string, contexts map[string]map[string]interface{}) error {
	switch val := data.(type) {
	case string:
		_, err := resolveString(val, contextName, contexts)
		return err
	case map[string]interface{}:
		return resolveMap(val, contextName, contexts)
	case map[string]any: // Handle 'any' type
		return resolveMap(val, contextName, contexts)
	case []interface{}:
		return resolveSlice(val, contextName, contexts)
	case []any: // Handle 'any' type
		return resolveSlice(val, contextName, contexts)
	}
	return nil
}

func resolveMap(data map[string]any, contextName string, contexts map[string]map[string]interface{}) error {
	for k, v := range data {
		switch val := v.(type) {
		case string:
			resolved, err := resolveString(val, contextName, contexts)
			if err != nil { return err }
			data[k] = resolved
		case map[string]any:
			if err := resolveMap(val, contextName, contexts); err != nil { return err }
		case []any:
			if err := resolveSlice(val, contextName, contexts); err != nil { return err }
		}
	}
	return nil
}

func resolveSlice(data []any, contextName string, contexts map[string]map[string]interface{}) error {
	for i, v := range data {
		switch val := v.(type) {
		case string:
			resolved, err := resolveString(val, contextName, contexts)
			if err != nil { return err }
			data[i] = resolved
		case map[string]any:
			if err := resolveMap(val, contextName, contexts); err != nil { return err }
		case []any:
			if err := resolveSlice(val, contextName, contexts); err != nil { return err }
		}
	}
	return nil
}


func resolveString(s string, contextName string, contexts map[string]map[string]interface{}) (string, error) {
	matches := templateRegex.FindAllStringSubmatch(s, -1)
	if matches == nil { return s, nil }

	result := s
	for _, match := range matches {
		fullPlaceholder := match[0]
		varName := match[1]
		ctxName, key := contextName, varName

		if parts := strings.SplitN(varName, ".", 2); len(parts) == 2 {
			ctxName, key = parts[0], parts[1]
		}

		value, err := getContextValue(ctxName, key, contexts)
		if err != nil { return s, fmt.Errorf("failed to resolve %s: %w", fullPlaceholder, err) }
		result = strings.Replace(result, fullPlaceholder, value, -1)
	}
	return result, nil
}

func getContextValue(contextName, key string, contexts map[string]map[string]interface{}) (string, error) {
	if ctx, ok := contexts[contextName]; ok {
		if val, ok := ctx[key]; ok {
			return fmt.Sprintf("%v", val), nil
		}
	}
	return "", fmt.Errorf("context variable not found: '%s.%s'", contextName, key)
}

func storeResponseValues(resp *http.Response, body []byte, test *TestCase, contexts map[string]map[string]interface{}) {
	if _, ok := contexts[test.ContextName]; !ok {
		contexts[test.ContextName] = make(map[string]interface{})
	}

	var bodyData map[string]interface{}
	json.Unmarshal(body, &bodyData) // Ignore error

	for varName, source := range test.StoreResponse {
		var value interface{}
		var found bool

		if strings.HasPrefix(source, "body.") {
			path := strings.TrimPrefix(source, "body.")
			value, found = getValueFromMap(bodyData, path)
			if !found { fmt.Printf("🟡 WARN: Could not find JSON path '%s'\n", path) }
		} else if strings.HasPrefix(source, "headers.") {
			value = resp.Header.Get(strings.TrimPrefix(source, "headers."))
			found = (value != "")
		} else if source == "status_code" {
			value = resp.StatusCode
			found = true
		} else {
			fmt.Printf("🟡 WARN: Unknown 'store_response' source: %s\n", source)
		}

		if found {
			fmt.Printf("Context: Storing [%s] %s.%s = %v\n", test.ContextName, test.ContextName, varName, value)
			contexts[test.ContextName][varName] = value
		}
	}
}

func getValueFromMap(data map[string]interface{}, path string) (interface{}, bool) {
	parts := strings.Split(path, ".")
	current := interface{}(data)
	for _, part := range parts {
		m, ok := current.(map[string]interface{})
		if !ok { return nil, false }
		val, ok := m[part]
		if !ok { return nil, false }
		current = val
	}
	return current, true
}
