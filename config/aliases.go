package config

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// URLAlias represents a URL alias mapping
type URLAlias struct {
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
}

// URLAliasConfig holds all URL aliases
type URLAliasConfig struct {
	Aliases []URLAlias `yaml:"aliases"`
}

// AliasResolver resolves URL aliases to actual URLs
type AliasResolver struct {
	aliases map[string]string
}

// NewAliasResolver creates a new alias resolver from a map
func NewAliasResolver(aliases map[string]string) *AliasResolver {
	return &AliasResolver{
		aliases: aliases,
	}
}

// LoadFromFile loads URL aliases from a YAML file
func (ar *AliasResolver) LoadFromFile(filePath string) error {
	if filePath == "" {
		return nil // No alias file configured
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read alias file %s: %w", filePath, err)
	}

	var config URLAliasConfig
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return fmt.Errorf("failed to parse alias file %s: %w", filePath, err)
	}

	ar.aliases = make(map[string]string)
	for _, alias := range config.Aliases {
		ar.aliases[alias.Name] = alias.URL
	}

	return nil
}

// LoadFromEnv loads URL aliases from environment variables
// Format: GO_API_TESTER_ALIAS_<NAME>=<URL>
// Example: GO_API_TESTER_ALIAS_USERS=https://api.example.com/users
func (ar *AliasResolver) LoadFromEnv() error {
	if ar.aliases == nil {
		ar.aliases = make(map[string]string)
	}

	prefix := "GO_API_TESTER_ALIAS_"
	for _, env := range os.Environ() {
		if strings.HasPrefix(env, prefix) {
			parts := strings.SplitN(env, "=", 2)
			if len(parts) == 2 {
				name := strings.TrimPrefix(parts[0], prefix)
				url := parts[1]
				ar.aliases[name] = url
			}
		}
	}

	return nil
}

// Resolve resolves a URL that may contain an alias
// If the URL starts with '@', it's treated as an alias reference
// Examples:
//
//	"@users" -> "https://api.example.com/users"
//	"@users/{{user_id}}" -> "https://api.example.com/users/123"
//	"https://api.example.com/posts" -> "https://api.example.com/posts" (unchanged)
func (ar *AliasResolver) Resolve(urlOrAlias string) (string, error) {
	if urlOrAlias == "" {
		return "", fmt.Errorf("URL or alias cannot be empty")
	}

	// If not an alias reference, return as-is
	if !strings.HasPrefix(urlOrAlias, "@") {
		return urlOrAlias, nil
	}

	// Extract alias name and potential path suffix
	parts := strings.SplitN(urlOrAlias[1:], "/", 2)
	aliasName := parts[0]

	// Look up alias
	baseURL, ok := ar.aliases[aliasName]
	if !ok {
		return "", fmt.Errorf("unknown URL alias: %s", aliasName)
	}

	// If there's a path suffix, append it
	if len(parts) > 1 {
		// Ensure clean path joining (no double slashes)
		if strings.HasSuffix(baseURL, "/") {
			return baseURL + parts[1], nil
		}
		return baseURL + "/" + parts[1], nil
	}

	return baseURL, nil
}

// GetAlias retrieves a single alias by name
func (ar *AliasResolver) GetAlias(name string) (string, error) {
	if url, ok := ar.aliases[name]; ok {
		return url, nil
	}
	return "", fmt.Errorf("unknown URL alias: %s", name)
}

// GetAllAliases returns all configured aliases
func (ar *AliasResolver) GetAllAliases() map[string]string {
	return ar.aliases
}

// AddAlias adds or updates an alias
func (ar *AliasResolver) AddAlias(name, url string) {
	if ar.aliases == nil {
		ar.aliases = make(map[string]string)
	}
	ar.aliases[name] = url
}

// HasAlias checks if an alias exists
func (ar *AliasResolver) HasAlias(name string) bool {
	_, ok := ar.aliases[name]
	return ok
}

// String returns a string representation of all aliases
func (ar *AliasResolver) String() string {
	if len(ar.aliases) == 0 {
		return "No aliases configured"
	}

	var output strings.Builder
	output.WriteString("URL Aliases:\n")
	for name, url := range ar.aliases {
		output.WriteString(fmt.Sprintf("  @%s => %s\n", name, url))
	}
	return output.String()
}
