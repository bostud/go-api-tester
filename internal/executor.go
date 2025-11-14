package internal

import (
	"fmt"
	"sync"
)

// BuildExecutionStages performs a topological sort to create parallel "stages"
func BuildExecutionStages(tests []TestCase) ([][]TestCase, error) {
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
			if degree > 0 {
				cycleTests = append(cycleTests, name)
			}
		}
		return nil, fmt.Errorf("cyclic dependency detected. Tests in cycle: %v", cycleTests)
	}

	return stages, nil
}

// ExecuteStages executes all stages sequentially, with tests in each stage running in parallel
func ExecuteStages(stages [][]TestCase, runner *TestRunner) {
	for i, stage := range stages {
		fmt.Printf("\n--- Executing Stage %d with %d parallel tests ---\n", i+1, len(stage))
		var wg sync.WaitGroup
		wg.Add(len(stage))

		for _, test := range stage {
			go runner.RunTest(test, &wg)
		}

		wg.Wait()
		fmt.Println("--- Stage Complete ---")
	}
}
