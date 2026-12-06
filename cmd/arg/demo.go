package main

import (
	"embed"
	"fmt"

	"github.com/Manshal-Git/releaseguard/internal/manifest"
	"github.com/Manshal-Git/releaseguard/internal/policy"
	"github.com/Manshal-Git/releaseguard/internal/report"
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
			*exitCode = verdict.ExitCode()
			result := report.Comparison{
				Module:      demoModule,
				Source:      manifestPath,
				Profile:     selected,
				Permissions: comparison,
				Verdict:     verdict,
			}
			return result.WriteText(command.OutOrStdout())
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
