package cmd

import (
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/jewharton/git-restack/internal/git"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:           "git-restack",
	Short:         "git-restack manages a stack of Git branches",
	Args:          cobra.NoArgs,
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		doContinue, err := cmd.Flags().GetBool("continue")
		if err != nil {
			return err
		}

		if doContinue {
			if err := continueRestack(); err != nil {
				return err
			}
		}

		return restack()
	},
}

// Execute executes the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().Bool("continue", false, "continue after resolving a rebase conflict")
}

func restack() error {
	clean, err := git.IsWorkingTreeClean()
	if err != nil {
		return fmt.Errorf("error checking working tree: %w", err)
	}
	if !clean {
		return fmt.Errorf(
			"The working tree is not clean.\n" +
				"Please, commit your changes or stash them before you can restack.")
	}

	rebasing, err := git.RebaseInProgress()
	if err != nil {
		return fmt.Errorf("error checking rebase status: %w", err)
	}
	if rebasing {
		return fmt.Errorf(
			"Cannot restack because a rebase is in progress.\n" +
				"If you are trying to resume a paused restack, run \"git-restack --continue\".\n" +
				"Otherwise, please continue or abort the current rebase first.")
	}

	curBranch, err := git.CurrentBranch()
	if err != nil {
		return fmt.Errorf("error getting current branch: %w", err)
	}

	stacks, err := loadConfig()
	if err != nil {
		return fmt.Errorf("error loading config: %w", err)
	}

	if err := stacks.validate(); err != nil {
		return fmt.Errorf("error validating config: %w", err)
	}

	branches := stacks.getBranchDescendants(curBranch)
	if branches == nil {
		return fmt.Errorf("no descendants found for current branch %q", curBranch)
	}

	fmt.Printf("Found %d descendant branch(es):\n", len(branches))
	for _, branch := range branches {
		fmt.Printf("  %s\n", branch)
	}
	fmt.Println()

	onto := curBranch
	for i, branch := range branches {
		fmt.Printf("[%d/%d] %s -> %s\n", i+1, len(branches), branch, onto)

		if err := git.Checkout(branch); err != nil {
			return fmt.Errorf("error checking out %q: %w", branch, err)
		}

		// Clean checkouts can sometimes dirty the working tree.
		clean, err := git.IsWorkingTreeClean()
		if err != nil {
			return fmt.Errorf("checking working tree after checkout: %w", err)
		}
		if !clean {
			return fmt.Errorf(
				"The working tree became dirty after checking out %q.\n"+
					"Please, resolve the issues before continuing.", branch)
		}

		if err := git.RebaseOnto(onto); err != nil {
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) {
				return fmt.Errorf("error rebasing %q onto %q: %w", branch, onto, err)
			}

			rebasing, err := git.RebaseInProgress()
			if err != nil {
				return fmt.Errorf("error checking rebase status: %w", err)
			}
			if rebasing {
				return fmt.Errorf(
					"Rebase conflict while rebasing %q onto %q\n"+
						"Restacking has stopped. To continue, resolve all conflicts manually, mark them as\n"+
						"resolved with \"git add/rm <conflicted_files>\", then run \"git-restack --continue\".\n"+
						"To abort and get back to the state before the rebase, run \"git rebase --abort\".",
					branch, onto)
			}

			return fmt.Errorf("error rebasing %q onto %q: %w", branch, onto, err)
		}

		onto = branch
	}

	fmt.Println("All branches restacked.")

	curBranch, err = git.CurrentBranch()
	if err != nil {
		return nil
	}

	fmt.Printf("Now on branch %s.\n", curBranch)
	return nil
}

func continueRestack() error {
	rebasing, err := git.RebaseInProgress()
	if err != nil {
		return fmt.Errorf("error checking rebase status: %w", err)
	}
	if !rebasing {
		return fmt.Errorf(
			"No rebase in progress.\n" +
				"\"git-restack --continue\" is only valid when a rebase is paused due to conflicts.\n" +
				"Run \"git-restack\" to start a new restack.")
	}

	unstaged, err := git.HasUnstagedChanges()
	if err != nil {
		return fmt.Errorf("error checking for unstaged changes: %w", err)
	}
	if unstaged {
		return fmt.Errorf(
			"There are unstaged changes in the working tree.\n" +
				"Please, stage or discard all changes before running \"git-restack --continue\".")
	}

	fmt.Println("Continuing rebase...")
	if err := git.RebaseContinue(); err != nil {
		return fmt.Errorf("error continuing rebase: %w", err)
	}

	fmt.Println("Rebase continued successfully.")

	curBranch, err := git.CurrentBranch()
	if err != nil {
		return nil
	}

	fmt.Printf("Now on branch %q.\n", curBranch)
	return nil
}
