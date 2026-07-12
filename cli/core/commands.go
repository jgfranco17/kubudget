package core

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/jgfranco17/kubudget/internal/doc"
)

func GetValidate() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "validate",
		Short: "Run the validation operations.",
		Long:  "Validate a manifest according to the configuration.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.Println("Running validation operations...")
			return nil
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
