package manifest

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
)

type Comparison struct {
	Added  []string
	Issues []Issue
}

type Issue struct {
	Snapshot string
	Err      error
}

type Reader func(path string) ([]byte, error)

func Compare(path string, baseline, candidate Reader) Comparison {
	before, baselineErr := readPermissions(path, baseline)
	after, candidateErr := readPermissions(path, candidate)

	var result Comparison
	if baselineErr != nil {
		result.Issues = append(result.Issues, Issue{"baseline", baselineErr})
	}
	if candidateErr != nil {
		result.Issues = append(result.Issues, Issue{"candidate", candidateErr})
	}
	if len(result.Issues) > 0 {
		return result
	}
	for name := range after {
		if _, existed := before[name]; !existed {
			result.Added = append(result.Added, name)
		}
	}
	slices.Sort(result.Added)
	return result
}

func readPermissions(path string, snapshot Reader) (map[string]struct{}, error) {
	data, err := snapshot(path)
	if err != nil {
		return nil, err
	}

	decoder := xml.NewDecoder(bytes.NewReader(data))
	names := make(map[string]struct{})
	depth := 0
	hasRoot := false
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("invalid manifest XML: %w", err)
		}
		switch element := token.(type) {
		case xml.StartElement:
			switch depth {
			case 0:
				if hasRoot || element.Name != (xml.Name{Local: "manifest"}) {
					return nil, fmt.Errorf("expected a single manifest root element")
				}
				hasRoot = true
			case 1:
				if err := addPermission(names, element); err != nil {
					return nil, err
				}
			}
			depth++
		case xml.EndElement:
			depth--
		case xml.CharData:
			if depth == 0 && strings.TrimSpace(string(element)) != "" {
				return nil, fmt.Errorf("unexpected text outside the manifest root")
			}
		}
	}
	if !hasRoot {
		return nil, fmt.Errorf("manifest root is missing")
	}
	return names, nil
}

const androidNamespace = "http://schemas.android.com/apk/res/android"

var literalName = regexp.MustCompile(`^[\pL_][\pL\pN_]*(\.[\pL_][\pL\pN_]*)*$`)

func addPermission(names map[string]struct{}, element xml.StartElement) error {
	if element.Name.Local == "uses-permission" && element.Name.Space == "" {
		var name string
		for _, attribute := range element.Attr {
			if attribute.Name == (xml.Name{Space: androidNamespace, Local: "name"}) {
				if name != "" || !literalName.MatchString(attribute.Value) {
					return fmt.Errorf("uses-permission requires one literal android:name")
				}
				name = attribute.Value
			}
		}
		if name == "" {
			return fmt.Errorf("uses-permission is missing a literal android:name")
		}
		names[name] = struct{}{}
		return nil
	}
	if element.Name.Local == "uses-permission" || strings.HasPrefix(element.Name.Local, "uses-permission-sdk-") {
		return fmt.Errorf("unsupported permission declaration %s", element.Name.Local)
	}
	return nil
}
