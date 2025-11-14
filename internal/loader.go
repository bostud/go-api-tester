package internal

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// LoadTestsFromDirectory walks a directory and parses all .yaml/.yml files
func LoadTestsFromDirectory(dir string) ([]TestCase, error) {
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
