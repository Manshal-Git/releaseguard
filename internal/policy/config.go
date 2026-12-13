package policy

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	Profile      string
	SHA256       string
	Translations *TranslationConfig
}

func Load(filename string) (Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return Config{}, fmt.Errorf("read policy %q: %w", filename, err)
	}
	config, err := parseConfig(data)
	if err != nil {
		return Config{}, fmt.Errorf("invalid policy %q: %w", filename, err)
	}
	config.SHA256 = fmt.Sprintf("%x", sha256.Sum256(data))
	return config, nil
}

func parseConfig(data []byte) (Config, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	var document yaml.Node
	if err := decoder.Decode(&document); err != nil {
		return Config{}, fmt.Errorf("read YAML document: %w", err)
	}
	if err := decoder.Decode(&yaml.Node{}); err != io.EOF {
		if err != nil {
			return Config{}, fmt.Errorf("read YAML document: %w", err)
		}
		return Config{}, fmt.Errorf("expected a single YAML document")
	}
	root := document.Content[0]
	if root.Kind != yaml.MappingNode || root.ShortTag() != "!!map" {
		return Config{}, fmt.Errorf("expected a mapping with version and profile")
	}

	fields := make(map[string]*yaml.Node, 2)
	for index := 0; index < len(root.Content); index += 2 {
		key := root.Content[index]
		if key.Kind != yaml.ScalarNode || key.ShortTag() != "!!str" || (key.Value != "version" && key.Value != "profile" && key.Value != "translations") {
			return Config{}, fmt.Errorf("unknown field %q", key.Value)
		}
		if _, exists := fields[key.Value]; exists {
			return Config{}, fmt.Errorf("duplicate field %q", key.Value)
		}
		fields[key.Value] = root.Content[index+1]
	}

	versionNode, profileNode := fields["version"], fields["profile"]
	if versionNode == nil || profileNode == nil {
		return Config{}, fmt.Errorf("version and profile are required")
	}
	var version int
	if versionNode.Kind != yaml.ScalarNode || versionNode.ShortTag() != "!!int" || versionNode.Decode(&version) != nil || version != 1 {
		return Config{}, fmt.Errorf("version must be the integer 1")
	}
	if profileNode.Kind != yaml.ScalarNode || profileNode.ShortTag() != "!!str" || (profileNode.Value != "starter" && profileNode.Value != "strict") {
		return Config{}, fmt.Errorf("profile must be starter or strict")
	}
	config := Config{Profile: profileNode.Value}
	if node := fields["translations"]; node != nil {
		translations, err := parseTranslations(node)
		if err != nil {
			return Config{}, err
		}
		config.Translations = &translations
	}
	return config, nil
}

type TranslationConfig struct {
	ResourceRoots   []string
	RequiredLocales []string
}

func parseTranslations(node *yaml.Node) (TranslationConfig, error) {
	var config TranslationConfig
	if node.Kind != yaml.MappingNode || node.ShortTag() != "!!map" {
		return config, fmt.Errorf("translations must be a mapping")
	}
	for i := 0; i < len(node.Content); i += 2 {
		key, value := node.Content[i], node.Content[i+1]
		var target *[]string
		var valid func(string) bool
		switch key.Value {
		case "resource_roots":
			target, valid = &config.ResourceRoots, validResourceRoot
		case "required_locales":
			target, valid = &config.RequiredLocales, validLocale
		default:
			return config, fmt.Errorf("unknown translations field %q", key.Value)
		}
		if key.Kind != yaml.ScalarNode || key.ShortTag() != "!!str" || *target != nil {
			return config, fmt.Errorf("invalid or duplicate translations field %q", key.Value)
		}
		entries, err := parseTranslationList(value, valid)
		if err != nil {
			return config, fmt.Errorf("translations.%s: %w", key.Value, err)
		}
		*target = entries
	}
	if config.ResourceRoots == nil || config.RequiredLocales == nil {
		return config, fmt.Errorf("translations requires resource_roots and required_locales")
	}
	return config, nil
}

func parseTranslationList(node *yaml.Node, valid func(string) bool) ([]string, error) {
	if node.Kind != yaml.SequenceNode || node.ShortTag() != "!!seq" || len(node.Content) == 0 {
		return nil, fmt.Errorf("expected a nonempty list")
	}
	entries := make([]string, 0, len(node.Content))
	seen := make(map[string]bool)
	for _, entry := range node.Content {
		if entry.Kind != yaml.ScalarNode || entry.ShortTag() != "!!str" || !valid(entry.Value) {
			return nil, fmt.Errorf("invalid entry %q", entry.Value)
		}
		if seen[entry.Value] {
			return nil, fmt.Errorf("duplicate entry %q", entry.Value)
		}
		seen[entry.Value] = true
		entries = append(entries, entry.Value)
	}
	return entries, nil
}

func validResourceRoot(root string) bool {
	return fs.ValidPath(root) && root != "." && !strings.ContainsAny(root, "\\\x00*?[]:")
}

var localeFolder = regexp.MustCompile("^values-[a-z]{2,3}(-r[A-Z]{2})?$")

func validLocale(locale string) bool {
	return localeFolder.MatchString(locale) && locale != "values-car"
}
