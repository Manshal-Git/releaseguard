package report

import (
	"fmt"
	"strings"
)

const translationRuleID = "resources.translation.missing_added"

const translationScope = "Simple strings in configured values folders. Aliases, typed string items, nested markup, plurals, arrays, variant overlays and other qualified folders are excluded."

func (result Comparison) writeTranslationText(output *strings.Builder) {
	if len(result.Translations) == 0 {
		return
	}
	fmt.Fprintf(output, "Translation scope: %s\n", translationScope)
	for _, locale := range result.Translations {
		status := "verified"
		if len(locale.Issues) != 0 {
			status = "unverified"
		}
		fmt.Fprintf(output, "Translation coverage for %s: %s (%s)\n", locale.Locale, status, strings.Join(locale.Roots, ", "))
		for _, issue := range locale.Issues {
			fmt.Fprintf(output, "  %s: %s: %v\n", issue.Commit, issue.Path, issue.Err)
		}
		if status == "verified" && len(locale.Findings) == 0 {
			fmt.Fprintln(output, "  Newly missing translations: none")
		}
		for _, gap := range locale.Findings {
			fmt.Fprintf(output, "  Newly missing %s: %s %s\n", gap.Key, result.Head, gap.HeadDefault)
			if gap.BaseLocalized != "" {
				fmt.Fprintf(output, "    Base translation: %s %s\n", result.Base, gap.BaseLocalized)
			}
		}
	}
}

func (result Comparison) appendTranslationJSON(findings []finding, checks []coverage) ([]finding, []coverage) {
	for _, locale := range result.Translations {
		check := coverage{
			RuleID: translationRuleID, Status: "verified", Locale: locale.Locale,
			ResourceRoots: locale.Roots, Scope: translationScope,
		}
		for _, issue := range locale.Issues {
			check.Status = "unverified"
			check.Issues = append(check.Issues, evidence{Commit: issue.Commit, Path: issue.Path, Reason: issue.Err.Error()})
		}
		checks = append(checks, check)
		for _, gap := range locale.Findings {
			item := finding{
				RuleID: translationRuleID, Locale: locale.Locale, ResourceKey: gap.Key,
				Evidence: evidence{Commit: result.Head, Path: gap.HeadDefault},
			}
			if gap.BaseLocalized != "" {
				item.BaseLocalized = &evidence{Commit: result.Base, Path: gap.BaseLocalized}
			}
			findings = append(findings, item)
		}
	}
	return findings, checks
}
