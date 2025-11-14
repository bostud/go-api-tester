package internal

import (
	"fmt"
	"regexp"
	"strings"
)

var templateRegex = regexp.MustCompile(`\{\{([a-zA-Z0-9_.-]+)\}\}`)

// ResolveTemplates resolves all template variables in a test case
func ResolveTemplates(test *TestCase, contexts map[string]map[string]interface{}) error {
	var err error
	resolver := func(s string) (string, error) {
		return ResolveString(s, test.ContextName, contexts)
	}

	test.Address, err = resolver(test.Address)
	if err != nil {
		return fmt.Errorf("address: %w", err)
	}

	for k, v := range test.QueryParams {
		test.QueryParams[k], err = resolver(v)
		if err != nil {
			return fmt.Errorf("query param %s: %w", k, err)
		}
	}

	if test.Payload != nil {
		if err := ResolveAny(test.Payload, test.ContextName, contexts); err != nil {
			return fmt.Errorf("payload: %w", err)
		}
	}
	return nil
}

// ResolveAny resolves templates in any type
func ResolveAny(data any, contextName string, contexts map[string]map[string]interface{}) error {
	switch val := data.(type) {
	case string:
		_, err := ResolveString(val, contextName, contexts)
		return err
	case map[string]any:
		return ResolveMap(val, contextName, contexts)
	case []any:
		return ResolveSlice(val, contextName, contexts)
	}
	return nil
}

// ResolveMap resolves templates in a map
func ResolveMap(data map[string]any, contextName string, contexts map[string]map[string]interface{}) error {
	for k, v := range data {
		switch val := v.(type) {
		case string:
			resolved, err := ResolveString(val, contextName, contexts)
			if err != nil {
				return err
			}
			data[k] = resolved
		case map[string]any:
			if err := ResolveMap(val, contextName, contexts); err != nil {
				return err
			}
		case []any:
			if err := ResolveSlice(val, contextName, contexts); err != nil {
				return err
			}
		}
	}
	return nil
}

// ResolveSlice resolves templates in a slice
func ResolveSlice(data []any, contextName string, contexts map[string]map[string]interface{}) error {
	for i, v := range data {
		switch val := v.(type) {
		case string:
			resolved, err := ResolveString(val, contextName, contexts)
			if err != nil {
				return err
			}
			data[i] = resolved
		case map[string]any:
			if err := ResolveMap(val, contextName, contexts); err != nil {
				return err
			}
		case []any:
			if err := ResolveSlice(val, contextName, contexts); err != nil {
				return err
			}
		}
	}
	return nil
}

// ResolveString resolves template variables in a string
func ResolveString(s string, contextName string, contexts map[string]map[string]interface{}) (string, error) {
	matches := templateRegex.FindAllStringSubmatch(s, -1)
	if matches == nil {
		return s, nil
	}

	result := s
	for _, match := range matches {
		fullPlaceholder := match[0]
		varName := match[1]
		ctxName, key := contextName, varName

		if parts := strings.SplitN(varName, ".", 2); len(parts) == 2 {
			ctxName, key = parts[0], parts[1]
		}

		value, err := GetContextValue(ctxName, key, contexts)
		if err != nil {
			return s, fmt.Errorf("failed to resolve %s: %w", fullPlaceholder, err)
		}
		result = strings.Replace(result, fullPlaceholder, value, -1)
	}
	return result, nil
}

// GetContextValue retrieves a value from the execution contexts
func GetContextValue(contextName, key string, contexts map[string]map[string]interface{}) (string, error) {
	if ctx, ok := contexts[contextName]; ok {
		if val, ok := ctx[key]; ok {
			return fmt.Sprintf("%v", val), nil
		}
	}
	return "", fmt.Errorf("context variable not found: '%s.%s'", contextName, key)
}
