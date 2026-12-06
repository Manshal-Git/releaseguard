package policy

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	Profile string
	SHA256  string
}

func Load(filename string) (Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return Config{}, fmt.Errorf("read policy %q: %w", filename, err)
	}
	profile, err := parseProfile(data)
	if err != nil {
		return Config{}, fmt.Errorf("invalid policy %q: %w", filename, err)
	}
	return Config{Profile: profile, SHA256: fmt.Sprintf("%x", sha256.Sum256(data))}, nil
}

func parseProfile(data []byte) (string, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	var document yaml.Node
	if err := decoder.Decode(&document); err != nil {
		return "", fmt.Errorf("read YAML document: %w", err)
	}
	if err := decoder.Decode(&yaml.Node{}); err != io.EOF {
		if err != nil {
			return "", fmt.Errorf("read YAML document: %w", err)
		}
		return "", fmt.Errorf("expected a single YAML document")
	}
	root := document.Content[0]
	if root.Kind != yaml.MappingNode || root.ShortTag() != "!!map" {
		return "", fmt.Errorf("expected a mapping with version and profile")
	}

	fields := make(map[string]*yaml.Node, 2)
	for index := 0; index < len(root.Content); index += 2 {
		key := root.Content[index]
		if key.Kind != yaml.ScalarNode || key.ShortTag() != "!!str" || (key.Value != "version" && key.Value != "profile") {
			return "", fmt.Errorf("unknown field %q", key.Value)
		}
		if _, exists := fields[key.Value]; exists {
			return "", fmt.Errorf("duplicate field %q", key.Value)
		}
		fields[key.Value] = root.Content[index+1]
	}

	versionNode, profileNode := fields["version"], fields["profile"]
	if versionNode == nil || profileNode == nil {
		return "", fmt.Errorf("version and profile are required")
	}
	var version int
	if versionNode.Kind != yaml.ScalarNode || versionNode.ShortTag() != "!!int" || versionNode.Decode(&version) != nil || version != 1 {
		return "", fmt.Errorf("version must be the integer 1")
	}
	if profileNode.Kind != yaml.ScalarNode || profileNode.ShortTag() != "!!str" || (profileNode.Value != "starter" && profileNode.Value != "strict") {
		return "", fmt.Errorf("profile must be starter or strict")
	}
	return profileNode.Value, nil
}
