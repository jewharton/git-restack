package git

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Run runs a git command and returns its stdout.
func Run(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", &CommandError{
			args:   args,
			stdout: stdout.String(),
			stderr: stderr.String(),
			err:    err,
		}
	}

	return strings.TrimSpace(stdout.String()), nil
}

// RepoRoot returns the absolute path of the current repository's root.
func RepoRoot() (string, error) {
	return Run("rev-parse", "--show-toplevel")
}

// CurrentBranch returns the name of the branch that is currently checked out.
func CurrentBranch() (string, error) {
	branch, err := Run("symbolic-ref", "--short", "HEAD")
	if err != nil {
		return "", err
	}
	return branch, nil
}

// BranchExists returns whether the local branch with the provided name exists.
func BranchExists(name string) (bool, error) {
	stdout, err := Run("show-ref", "refs/heads/"+name, "--quiet")
	if err != nil {
		var exitErr *exec.ExitError
		if stdout == "" && errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// HasUnstagedChanges returns whether any tracked files have unstaged changes.
func HasUnstagedChanges() (bool, error) {
	if _, err := Run("diff", "--exit-code", "--quiet"); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
			return true, nil
		}
		return false, err
	}
	return false, nil
}

// IsWorkingTreeClean returns whether the working tree has been modified in any way.
func IsWorkingTreeClean() (bool, error) {
	out, err := Run("status", "--porcelain")
	if err != nil {
		return false, err
	}
	return out == "", nil
}

// Checkout checks out the branch with the specified name.
func Checkout(branch string) error {
	_, err := Run("checkout", branch)
	return err
}

// RebaseOnto rebases the tip of the current branch onto the branch with the specified name.
func RebaseOnto(onto string) error {
	_, err := Run("rebase", "--onto", onto, "HEAD~")
	return err
}

// RebaseContinue continues a rebase. The existing commit message is unchanged.
func RebaseContinue() error {
	args := []string{"rebase", "--continue"}
	cmd := exec.Command("git", args...)
	cmd.Env = append(os.Environ(), "GIT_EDITOR=true")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return &CommandError{
			args: args,
			err:  err,
		}
	}

	return nil
}

// RebaseInProgress returns true when a rebase is currently in progress.
func RebaseInProgress() (bool, error) {
	root, err := RepoRoot()
	if err != nil {
		return false, err
	}
	for _, dir := range []string{"rebase-merge", "rebase-apply"} {
		path := filepath.Join(root, ".git", dir)
		_, err := os.Stat(path)
		if err == nil {
			return true, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return false, fmt.Errorf("error attempting to stat %q: %w", path, err)
		}
	}
	return false, nil
}
