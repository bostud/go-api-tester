package main

import (
	"flag"
	"log"
	"os"

	"github.com/bostud/go-api-tester/api"
	"github.com/bostud/go-api-tester/config"
)

// main is a simple CLI entry point that uses the go-api-tester library
func main() {
	// Load configuration from environment variables and flags
	cfg := config.FromEnv()

	// Allow CLI flag to override environment variable
	testsDir := flag.String("dir", cfg.TestsDir, "Directory containing YAML test files (overrides GO_API_TESTER_TESTS_DIR)")
	flag.Parse()

	if *testsDir != cfg.TestsDir {
		cfg.TestsDir = *testsDir
	}

	// Create a new tester instance
	tester, err := api.New(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize tester: %v", err)
	}
	defer tester.Close()

	// Load tests from the configured directory
	tests, err := tester.LoadTests(cfg.TestsDir)
	if err != nil {
		log.Fatalf("Failed to load tests: %v", err)
	}

	// Run the tests
	results := tester.RunTests(tests)

	// Exit with appropriate code
	if results.FailCount > 0 {
		os.Exit(1)
	}
}
