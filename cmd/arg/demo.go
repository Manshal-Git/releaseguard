package main

import (
	"embed"
	"fmt"
	"io"
	"strings"

	"github.com/Manshal-Git/releaseguard/internal/manifest"
	"github.com/Manshal-Git/releaseguard/internal/policy"
	"github.com/spf13/cobra"
)

func newDemoCommand(exitCode *int, baseline, candidate manifest.Reader) *cobra.Command {
	var selected string
	command := &cobra.Command{
		Use:   "demo",
		Short: "Compare permissions in two bundled Android manifests",
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			if selected != "starter" && selected != "strict" {
				return fmt.Errorf("unknown policy %q; choose starter or strict", selected)
			}
			comparison := manifest.Compare(manifestPath, baseline, candidate)
			verdict := policy.EvaluatePermissions(comparison, selected == "strict")
			switch verdict {
			case policy.Block:
				*exitCode = 1
			case policy.Review:
				*exitCode = 3
			default:
				*exitCode = 0
			}
			return printDemo(command.OutOrStdout(), selected, comparison, verdict)
		},
	}
	command.Flags().StringVar(&selected, "policy", "starter", "Demo policy (starter or strict)")
	return command
}

const demoModule = "app"
const manifestPath = demoModule + "/src/main/AndroidManifest.xml"

//go:embed fixtures/*/app/src/main/AndroidManifest.xml
var demoFixtures embed.FS

func embeddedSnapshot(snapshot string) manifest.Reader {
	return func(path string) ([]byte, error) {
		return demoFixtures.ReadFile("fixtures/" + snapshot + "/" + path)
	}
}

func printDemo(output io.Writer, selected string, comparison manifest.Comparison, verdict policy.Verdict) error {
	var report strings.Builder
	fmt.Fprintf(&report, "Policy: %s\nModule: %s\nSource: %s\n", selected, demoModule, manifestPath)
	fmt.Fprintln(&report, "Scope: source permission declarations only. Merged manifests and runtime permissions are outside this check.")
	if len(comparison.Issues) > 0 {
		fmt.Fprintln(&report, "Coverage: unverified")
		for _, issue := range comparison.Issues {
			fmt.Fprintf(&report, "  %s: %s: %v\n", issue.Snapshot, manifestPath, issue.Err)
		}
		fmt.Fprintln(&report, "Validate the affected evidence before deciding whether to proceed.")
	} else {
		fmt.Fprintln(&report, "Coverage: verified")
		if len(comparison.Added) == 0 {
			fmt.Fprintln(&report, "Added permissions: none")
		} else {
			fmt.Fprintln(&report, "Added permissions in candidate:")
			for _, name := range comparison.Added {
				fmt.Fprintf(&report, "  %s\n", name)
			}
		}
	}
	fmt.Fprintf(&report, "Verdict: %s\n", verdict)
	_, err := io.WriteString(output, report.String())
	return err
}
