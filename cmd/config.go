package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jewharton/git-restack/internal/git"

	"gopkg.in/yaml.v3"
)

const configFileName = ".restack.yaml"

type branchStacks [][]string

func loadConfig() (branchStacks, error) {
	root, err := git.RepoRoot()
	if err != nil {
		return nil, err
	}

	path := filepath.Join(root, configFileName)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var stacks branchStacks
	if err := yaml.Unmarshal(data, &stacks); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", configFileName, err)
	}

	for _, stack := range stacks {
		for branchIdx := range stack {
			stack[branchIdx] = strings.TrimSpace(stack[branchIdx])
		}
	}

	return stacks, nil
}

func (stacks branchStacks) validate() error {
	if len(stacks) == 0 {
		return errors.New("no stacks found")
	}

	seen := make(map[string]struct{})
	for stackIdx, stack := range stacks {
		if len(stack) == 0 {
			return fmt.Errorf("stack %d must not be empty", stackIdx+1)
		}
		for branchIdx, branchName := range stack {
			if branchName == "" {
				return fmt.Errorf("stack %d branch %d must not be empty", stackIdx+1, branchIdx+1)
			}

			if _, ok := seen[branchName]; ok {
				return fmt.Errorf("branch %q must not appear more than once", branchName)
			}
			seen[branchName] = struct{}{}

			exists, err := git.BranchExists(branchName)
			if err != nil {
				return err
			}
			if !exists {
				return fmt.Errorf("branch %q does not exist", branchName)
			}
		}
	}

	return nil
}

func (stacks branchStacks) getBranchDescendants(branch string) []string {
	for _, stack := range stacks {
		for branchIdx, iterBranch := range stack {
			if iterBranch == branch {
				return stack[branchIdx+1:]
			}
		}
	}
	return nil
}
