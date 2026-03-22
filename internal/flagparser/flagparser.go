package flagparser

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

type Flags struct {
	Repository string
	Method     string
	Format     string
}

var flags Flags

func ParseInput() (Flags, error) {
	rootCmd := rootCommand()

	if err := rootCmd.Execute(); err != nil {
		err = fmt.Errorf("Error: %v\n", err)
		return Flags{}, err
	}

	return flags, nil
}

func validateFlags(flags Flags) error {
	if flags.Repository != "." {
		if _, err := os.Stat(flags.Repository); os.IsNotExist(err) {
			return fmt.Errorf("repository path does not exist: %s", flags.Repository)
		}
	}

	validFormats := map[string]struct{}{
		"tabular":    {},
		"json":       {},
		"json-lines": {},
	}

	if _, ok := validFormats[flags.Format]; !ok {
		return fmt.Errorf("invalid format: %s", flags.Format)
	}

	validMethods := map[string]struct{}{
		"clone": {},
		"api":   {},
	}

	if _, ok := validMethods[flags.Method]; !ok {
		return fmt.Errorf("invalid get repository method: %s", flags.Method)
	}

	return nil
}

func rootCommand() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "ditud",
		Short: "Git update dependencies tool",
		Long:  "CLI tool to check Go module info and outdated dependencies",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateFlags(flags); err != nil {
				return err
			}
			return nil
		},
	}

	rootCmd.Flags().StringVarP(&flags.Repository, "repository", "r", ".",
		"path to git repository")
	rootCmd.Flags().StringVarP(&flags.Format, "format", "f", "tabular",
		"output format: tabular, json")
	rootCmd.Flags().StringVarP(&flags.Method, "method", "m", "api",
		"get repository methods: api, clone")

	rootCmd.SetHelpTemplate(
		`{{.Short}}
{{.Long}}
	
{{.UsageString}}`)

	return rootCmd
}
