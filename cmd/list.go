package cmd

import (
	"fmt"

	"github.com/jewharton/git-restack/internal/git"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:           "list",
	Short:         "show configured branch stacks",
	Args:          cobra.NoArgs,
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		stacks, err := loadConfig()
		if err != nil {
			return fmt.Errorf("error loading config: %w", err)
		}

		curBranch, err := git.CurrentBranch()
		if err != nil {
			return fmt.Errorf("error getting current branch: %w", err)
		}

		for stackIdx, stack := range stacks {
			if len(stacks) > 1 {
				fmt.Printf("Stack %d:\n", stackIdx+1)
			}
			for _, branch := range stack {
				if branch == curBranch {
					fmt.Printf("* ")
				} else {
					fmt.Printf("  ")
				}
				fmt.Println(branch)
			}
			if stackIdx != len(stacks)-1 {
				fmt.Println()
			}
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
