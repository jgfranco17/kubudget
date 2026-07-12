package core

import (
	"fmt"
	"os"

	"github.com/fatih/color"
	"github.com/spf13/cobra"

	"github.com/jgfranco17/dev-tooling-go/logging"
	"github.com/jgfranco17/kubudget/internal/doc"
	"github.com/jgfranco17/kubudget/internal/validation"
)

func GetValidate() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "validate",
		Short: "Run the validation operations.",
		Long:  "Validate a manifest according to the configuration.",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			logger := logging.FromContext(ctx)
			redText := color.New(color.FgRed).Add(color.Bold)
			greenText := color.New(color.FgGreen).Add(color.Bold)

			ruleChecker := validation.New(ctx)
			results, err := ruleChecker.Run(ctx, args)
			if err != nil {
				return fmt.Errorf("validation failure: %w", err)
			}

			violationCount := results.Count()
			if violationCount == 0 {
				greenText.Fprintln(cmd.OutOrStdout(), "No violations found!")
				return nil
			}

			logger.WithField("count", violationCount).Warn("Found violations")
			_, _ = redText.Fprintln(cmd.OutOrStdout(), results.Summary())
			return validation.ViolationErr
		},
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	return cmd
}

func GetDocsCommand() *cobra.Command {
	var outputFile string
	cmd := &cobra.Command{
		Use:    "docs",
		Short:  "Generate documentation for the CLI",
		Long:   "Generate markdown documentation for all available commands and their usage.",
		Hidden: true,
		Args:   cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			rootCmd := cmd.Root()
			docs, err := doc.GenerateMarkdown(rootCmd)
			if err != nil {
				return fmt.Errorf("failed to generate docs: %w", err)
			}

			if err := os.WriteFile(outputFile, []byte(docs), 0644); err != nil {
				return fmt.Errorf("failed to write docs to file %s: %w", outputFile, err)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Documentation written to %s\n", outputFile)
			return nil
		},
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	cmd.Flags().StringVarP(&outputFile, "output", "o", "docs/cli.md", "Output file path")
	return cmd
}
