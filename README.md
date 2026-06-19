# Git Restack

Git Restack is a small CLI application for stacking branches.

## Installation

Installation requires [Go](https://go.dev/).

```sh
go install https://github.com/jewharton/git-restack
```

## Setup

In a repository, create a `.restack.yaml` configuration file containing one or more stacks of branches, each ordered from base to tip:
```yaml
- - feat-1a
  - feat-1b
  - feat-1c

- - feat-2a
  - feat-2c
```

Add it to the repository's Git excludes to prevent it from being committed:

```sh
echo ".restack.yaml" >> .git/info/exclude
```

## Usage

Executing `git-restack` in a repository will select the descendants of the current branch from `.restack.yaml`. Their tips will each be rebased onto their ancestors.

If a rebase conflict occurs, the Git Restack stops. After the conflicts have been resolved, `git-restack --continue` may be executed. This is equivalent to executing `git rebase --continue`, accepting the existing commit message, and executing `git-restack`.

## Limitations

- A branch may not appear more than once anywhere in the configuration file.
- Only the first commit of each branch is selected.
