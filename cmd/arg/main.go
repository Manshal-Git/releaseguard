package main

import (
	"os"

	"github.com/spf13/cobra"
)

func main() {
	os.Exit(run())
}

func run() int {
	command := &cobra.Command{
		Use:          "arg",
		Short:        "Compare Android releases",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(command *cobra.Command, _ []string) error {
			return command.Help()
		},
	}
	exitCode := 0
	command.AddCommand(newDemoCommand(&exitCode, embeddedSnapshot("baseline"), embeddedSnapshot("candidate")))
	command.AddCommand(newCompareCommand(&exitCode))
	if err := command.Execute(); err != nil {
		return 2
	}
	return exitCode
}
