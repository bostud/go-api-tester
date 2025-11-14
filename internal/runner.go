package internal

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/bostud/go-api-tester/config"
)

// RunTest executes a single test as a goroutine
func (r *TestRunner) RunTest(test TestCase, wg *sync.WaitGroup) {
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
		r.SkipCount++
		r.failedTests[test.TestUniqueName] = fmt.Errorf("skipped, dep failed: %s", failedDepName)
		fmt.Printf("🟡 [SKIP] %s: Dependency '%s' failed.\n", test.Name, failedDepName)
		r.stateMutex.Unlock()
		return
	}

	// 2. Resolve templates
	if err := ResolveTemplates(&test, r.executionContexts); err != nil {
		r.FailCount++
		r.failedTests[test.TestUniqueName] = err
		fmt.Printf("🔴 [FAIL] %s: Error resolving templates: %v\n", test.Name, err)
		r.stateMutex.Unlock()
		return
	}
	r.stateMutex.Unlock()
	// --- END LOCKED SECTION ---

	// --- UNLOCKED SECTION: Prepare and run HTTP request ---
	// 3. Prepare request
	req, err := PrepareRequestWithAliases(&test, r.aliasResolver)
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
	StoreResponseValues(resp, responseBody, &test, r.executionContexts)

	// 6. Check results
	if resp.StatusCode != test.Expected.StatusCode {
		err := fmt.Errorf("expected status %d, got %d", test.Expected.StatusCode, resp.StatusCode)
		r.FailCount++
		r.failedTests[test.TestUniqueName] = err
		fmt.Printf("🔴 [FAIL] %s: %v\n", test.Name, err)
		return
	}

	// 7. Pass
	r.PassCount++
	fmt.Printf("🟢 [PASS] %s\n", test.Name)
}

// recordFailure is a helper to lock and record a failure
func (r *TestRunner) recordFailure(id, name, message string, err error) {
	r.stateMutex.Lock()
	defer r.stateMutex.Unlock()
	r.FailCount++
	r.failedTests[id] = err
	fmt.Printf("🔴 [FAIL] %s: %s: %v\n", name, message, err)
}

// PrepareRequest creates an *http.Request from a resolved TestCase
// Note: To use URL aliases, pass an AliasResolver. If nil, aliases are ignored.
func PrepareRequest(test *TestCase) (*http.Request, error) {
	return PrepareRequestWithAliases(test, nil)
}

// PrepareRequestWithAliases creates an *http.Request from a resolved TestCase with alias support
func PrepareRequestWithAliases(test *TestCase, resolver *config.AliasResolver) (*http.Request, error) {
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

	// 2. Resolve URL aliases if resolver is provided
	apiAddress := test.Address
	if resolver != nil && strings.HasPrefix(apiAddress, "@") {
		resolvedURL, err := resolver.Resolve(apiAddress)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve URL alias: %w", err)
		}
		apiAddress = resolvedURL
	}

	// 3. Prepare URL and Query Params
	fullURL, err := url.Parse(apiAddress)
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

	// 4. Create request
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

// StoreResponseValues stores response values in the execution context
func StoreResponseValues(resp *http.Response, body []byte, test *TestCase, contexts map[string]map[string]interface{}) {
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
			value, found = GetValueFromMap(bodyData, path)
			if !found {
				fmt.Printf("🟡 WARN: Could not find JSON path '%s'\n", path)
			}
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

// GetValueFromMap retrieves a value from a nested map using dot notation
func GetValueFromMap(data map[string]interface{}, path string) (interface{}, bool) {
	parts := strings.Split(path, ".")
	current := interface{}(data)
	for _, part := range parts {
		m, ok := current.(map[string]interface{})
		if !ok {
			return nil, false
		}
		val, ok := m[part]
		if !ok {
			return nil, false
		}
		current = val
	}
	return current, true
}
