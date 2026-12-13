package report

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/Manshal-Git/releaseguard/internal/manifest"
	"github.com/Manshal-Git/releaseguard/internal/policy"
	"github.com/Manshal-Git/releaseguard/internal/translation"
)

type Comparison struct {
	Base         string
	Head         string
	Module       string
	Source       string
	Profile      string
	PolicySHA256 string
	Permissions  manifest.Comparison
	Translations []translation.Result
	Verdict      policy.Verdict
}

func (result Comparison) WriteText(output io.Writer) error {
	var report strings.Builder
	fmt.Fprintf(&report, "Policy: %s\nModule: %s\nSource: %s\n", result.Profile, result.Module, result.Source)
	if result.Base != "" {
		fmt.Fprintf(&report, "Base: %s\nHead: %s\nPolicy SHA-256: %s\n", result.Base, result.Head, result.PolicySHA256)
	}
	fmt.Fprintln(&report, "Scope: source permission declarations only. Merged manifests and runtime permissions are outside this check.")
	if len(result.Permissions.Issues) > 0 {
		fmt.Fprintln(&report, "Coverage: unverified")
		for _, issue := range result.Permissions.Issues {
			fmt.Fprintf(&report, "  %s: %s: %v\n", result.revision(issue.Snapshot), result.Source, issue.Err)
		}
		fmt.Fprintln(&report, "Validate the affected evidence before deciding whether to proceed.")
	} else {
		fmt.Fprintln(&report, "Coverage: verified")
		if len(result.Permissions.Added) == 0 {
			fmt.Fprintln(&report, "Added permissions: none")
		} else {
			fmt.Fprintln(&report, "Added permissions in candidate:")
			for _, name := range result.Permissions.Added {
				fmt.Fprintf(&report, "  %s\n", name)
			}
		}
	}
	result.writeTranslationText(&report)
	fmt.Fprintf(&report, "Verdict: %s\n", result.Verdict)
	_, err := io.WriteString(output, report.String())
	return err
}

func (result Comparison) WriteJSON(output io.Writer) error {
	findings := make([]finding, 0, len(result.Permissions.Added))
	for _, permission := range result.Permissions.Added {
		findings = append(findings, finding{
			RuleID:     permissionRuleID,
			Permission: permission,
			Evidence:   evidence{Commit: result.Head, Path: result.Source},
		})
	}

	check := coverage{
		RuleID: permissionRuleID,
		Status: "verified",
		Path:   result.Source,
	}
	if len(result.Permissions.Issues) > 0 {
		check.Status = "unverified"
		for _, issue := range result.Permissions.Issues {
			check.Issues = append(check.Issues, evidence{
				Commit: result.revision(issue.Snapshot),
				Path:   result.Source,
				Reason: issue.Err.Error(),
			})
		}
	}

	findings, checks := result.appendTranslationJSON(findings, []coverage{check})
	encoder := json.NewEncoder(output)
	encoder.SetIndent("", "  ")
	return encoder.Encode(jsonComparison{
		SchemaVersion: 1,
		Base:          result.Base,
		Head:          result.Head,
		Module:        result.Module,
		Profile:       result.Profile,
		PolicySHA256:  result.PolicySHA256,
		Findings:      findings,
		Coverage:      checks,
		Verdict:       result.Verdict,
	})
}

func (result Comparison) revision(label string) string {
	if result.Base == "" {
		return label
	}
	if label == "baseline" {
		return result.Base
	}
	return result.Head
}

const permissionRuleID = "manifest.permission.added"

type jsonComparison struct {
	SchemaVersion int            `json:"schema_version"`
	Base          string         `json:"base_commit"`
	Head          string         `json:"head_commit"`
	Module        string         `json:"module"`
	Profile       string         `json:"policy_profile"`
	PolicySHA256  string         `json:"policy_sha256"`
	Findings      []finding      `json:"findings"`
	Coverage      []coverage     `json:"coverage"`
	Verdict       policy.Verdict `json:"verdict"`
}

type finding struct {
	RuleID        string    `json:"rule_id"`
	Permission    string    `json:"permission,omitempty"`
	Locale        string    `json:"locale,omitempty"`
	ResourceKey   string    `json:"resource_key,omitempty"`
	BaseLocalized *evidence `json:"base_localized_evidence,omitempty"`
	Evidence      evidence  `json:"evidence"`
}

type coverage struct {
	RuleID        string     `json:"rule_id"`
	Status        string     `json:"status"`
	Path          string     `json:"path,omitempty"`
	Locale        string     `json:"locale,omitempty"`
	ResourceRoots []string   `json:"resource_roots,omitempty"`
	Scope         string     `json:"scope,omitempty"`
	Issues        []evidence `json:"issues,omitempty"`
}

type evidence struct {
	Commit string `json:"commit"`
	Path   string `json:"path"`
	Reason string `json:"reason,omitempty"`
}
