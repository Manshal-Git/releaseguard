package translation

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/Manshal-Git/releaseguard/internal/snapshot"
)

type Result struct {
	Locale   string
	Roots    []string
	Findings []Finding
	Issues   []Issue
}

type Finding struct {
	Key           string
	HeadDefault   string
	BaseLocalized string
}

type Issue struct {
	Commit string
	Path   string
	Err    error
}

func Compare(ctx context.Context, base, head snapshot.Git, roots, locales []string) ([]Result, error) {
	roots = slices.Sorted(slices.Values(roots))
	locales = slices.Sorted(slices.Values(locales))
	before, err := inspect(ctx, base, roots, locales)
	if err != nil {
		return nil, err
	}
	after, err := inspect(ctx, head, roots, locales)
	if err != nil {
		return nil, err
	}

	results := make([]Result, 0, len(locales))
	for _, locale := range locales {
		result := Result{Locale: locale, Roots: roots}
		for _, revision := range []map[string]resources{before, after} {
			issues := slices.Concat(revision["values"].issues, revision[locale].issues)
			slices.SortStableFunc(issues, func(a, b Issue) int { return cmp.Compare(a.Path, b.Path) })
			result.Issues = append(result.Issues, issues...)
		}
		if len(result.Issues) == 0 {
			result.Findings = newGaps(before["values"], before[locale], after["values"], after[locale])
		}
		results = append(results, result)
	}
	return results, nil
}

func newGaps(baseDefault, baseLocale, headDefault, headLocale resources) []Finding {
	var findings []Finding
	for key, def := range headDefault.entries {
		oldDefault, hadDefault := baseDefault.entries[key]
		oldLocale, hadTranslation := baseLocale.entries[key]
		localized, hasTranslation := headLocale.entries[key]
		if def.excluded || oldDefault.excluded || oldLocale.excluded || localized.excluded ||
			!def.translatable || hasTranslation || (hadDefault && oldDefault.translatable && !hadTranslation) {
			continue
		}
		finding := Finding{Key: key, HeadDefault: def.path}
		if hadTranslation {
			finding.BaseLocalized = oldLocale.path
		}
		findings = append(findings, finding)
	}
	slices.SortFunc(findings, func(a, b Finding) int { return cmp.Compare(a.Key, b.Key) })
	return findings
}

type resources struct {
	entries map[string]definition
	issues  []Issue
}

type definition struct {
	path         string
	excluded     bool
	translatable bool
}

func inspect(ctx context.Context, revision snapshot.Git, roots, locales []string) (map[string]resources, error) {
	folders := append([]string{"values"}, locales...)
	result := make(map[string]resources, len(folders))
	available := make(map[string][]string, len(roots))
	var rootIssues []Issue
	for _, root := range roots {
		names, err := revision.ReadDir(ctx, root)
		if err != nil {
			if failure := recordIssue(&rootIssues, revision.Commit, root, err); failure != nil {
				return nil, failure
			}
			continue
		}
		available[root] = names
	}

	for _, folder := range folders {
		group := resources{entries: make(map[string]definition)}
		if folder == "values" {
			group.issues = slices.Clone(rootIssues)
		}
		for _, root := range roots {
			if !slices.Contains(available[root], folder) {
				continue
			}
			if err := group.readFolder(ctx, revision, path.Join(root, folder)); err != nil {
				return nil, err
			}
		}
		result[folder] = group
	}
	return result, nil
}

func (group *resources) readFolder(ctx context.Context, revision snapshot.Git, folder string) error {
	names, err := revision.ReadDir(ctx, folder)
	if err != nil {
		return recordIssue(&group.issues, revision.Commit, folder, err)
	}
	slices.Sort(names)
	for _, name := range names {
		if !strings.HasSuffix(name, ".xml") {
			continue
		}
		filename := path.Join(folder, name)
		data, err := revision.ReadFile(ctx, filename)
		if err == nil {
			err = group.readXML(data, filename)
		}
		if err != nil {
			if failure := recordIssue(&group.issues, revision.Commit, filename, err); failure != nil {
				return failure
			}
		}
	}
	return nil
}

func recordIssue(issues *[]Issue, commit, filename string, err error) error {
	var objectError *snapshot.ObjectError
	if errors.As(err, &objectError) {
		return objectError
	}
	if errors.Is(err, fs.ErrNotExist) {
		err = fmt.Errorf("path is absent from the commit")
	}
	*issues = append(*issues, Issue{Commit: commit, Path: filename, Err: err})
	return nil
}
