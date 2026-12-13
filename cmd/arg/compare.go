package main

import (
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/Manshal-Git/releaseguard/internal/manifest"
	"github.com/Manshal-Git/releaseguard/internal/policy"
	"github.com/Manshal-Git/releaseguard/internal/report"
	"github.com/Manshal-Git/releaseguard/internal/snapshot"
	"github.com/Manshal-Git/releaseguard/internal/translation"
	"github.com/spf13/cobra"
)

func newCompareCommand(exitCode *int) *cobra.Command {
	var options compareOptions
	command := &cobra.Command{
		Use:   "compare",
		Short: "Compare source permissions and configured translations in two local Git commits",
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			return runCompare(command, options, exitCode)
		},
	}
	flags := command.Flags()
	flags.StringVar(&options.base, "base", "", "Baseline local Git revision")
	flags.StringVar(&options.head, "head", "", "Candidate local Git revision")
	flags.StringVar(&options.module, "module", "", "Repository-relative module directory (. for root)")
	flags.StringVar(&options.policy, "policy", "", "Path to the YAML policy file")
	flags.StringVar(&options.format, "format", "text", "Report format (text or json)")
	for _, name := range []string{"base", "head", "module", "policy"} {
		_ = command.MarkFlagRequired(name)
	}
	return command
}

type compareOptions struct {
	base   string
	head   string
	module string
	policy string
	format string
}

func runCompare(command *cobra.Command, options compareOptions, exitCode *int) error {
	if options.format != "text" && options.format != "json" {
		return fmt.Errorf("unknown format %q; choose text or json", options.format)
	}
	module, err := moduleDirectory(options.module)
	if err != nil {
		return err
	}
	config, err := policy.Load(options.policy)
	if err != nil {
		return err
	}

	ctx := command.Context()
	base, err := snapshot.Resolve(ctx, options.base)
	if err != nil {
		return fmt.Errorf("--base: %w", err)
	}
	head, err := snapshot.Resolve(ctx, options.head)
	if err != nil {
		return fmt.Errorf("--head: %w", err)
	}

	source := path.Join(module, "src/main/AndroidManifest.xml")
	comparison := manifest.Compare(source, func(name string) ([]byte, error) {
		return base.ReadFile(ctx, name)
	}, func(name string) ([]byte, error) {
		return head.ReadFile(ctx, name)
	})
	for _, issue := range comparison.Issues {
		var objectError *snapshot.ObjectError
		if errors.As(issue.Err, &objectError) {
			return objectError
		}
	}

	var translations []translation.Result
	if settings := config.Translations; settings != nil {
		roots := make([]string, 0, len(settings.ResourceRoots))
		for _, root := range settings.ResourceRoots {
			roots = append(roots, path.Join(module, root))
		}
		translations, err = translation.Compare(ctx, base, head, roots, settings.RequiredLocales)
		if err != nil {
			return err
		}
	}
	verdict := policy.EvaluateComparison(comparison, config.Profile == "strict", translations)
	*exitCode = verdict.ExitCode()
	result := report.Comparison{
		Base:         base.Commit,
		Head:         head.Commit,
		Module:       module,
		Source:       source,
		Profile:      config.Profile,
		PolicySHA256: config.SHA256,
		Permissions:  comparison,
		Translations: translations,
		Verdict:      verdict,
	}
	if options.format == "json" {
		return result.WriteJSON(command.OutOrStdout())
	}
	return result.WriteText(command.OutOrStdout())
}

func moduleDirectory(module string) (string, error) {
	if module == "" || path.IsAbs(module) || strings.ContainsAny(module, "\\\x00") {
		return "", fmt.Errorf("invalid --module %q; use a repository-relative directory or .", module)
	}
	for component := range strings.SplitSeq(module, "/") {
		if component == ".." {
			return "", fmt.Errorf("invalid --module %q; parent traversal is unsupported", module)
		}
	}
	return path.Clean(module), nil
}
