# Fork patches

This fork (tomsozolins/jira-cli) follows upstream `main` (ankitpokhrel/jira-cli) and adds the patches below.
Each patch is one PR in this fork. Its PR description gives the purpose and the tests.

## Rules

- Open PRs only in tomsozolins/jira-cli, never in ankitpokhrel/jira-cli.
  `gh pr create` in a fork targets the parent repo by default, so always pass
  `--repo tomsozolins/jira-cli --base main`.
- Upstream sync: merge upstream `main` into fork `main`.
- A new patch: open its PR and add its row here in the same PR.
- Stacked PRs: merge only the PR that targets `main`. Then rebase the next PR onto `main`
  and retarget it to `main` before it merges, or its patch never reaches `main`.
- TODO: After each upstream release or sync, examine each row. If upstream has the same logic,
  open a PR that reverts the patch and removes its row. Also update the base version in `flake.nix`.

## Build and test

The fork has no CI build or tests. Do them locally.

- Before you push a PR, run `make ci` in the direnv dev shell.
- After a PR merges to `main`, build jira with Nix and push it to the `tomsozolins` Cachix cache:

```sh
nix build github:tomsozolins/jira-cli/<commit> --print-out-paths | cachix push tomsozolins
```

Build by the exact commit, so that the store path is the same as the one home-manager evaluates.
When a change touches `go.mod` or `go.sum`, update `vendorHash` in `flake.nix`.

## Patches

| PR | Patch | Upstream | Drop it when |
|---|---|---|---|
| https://github.com/tomsozolins/jira-cli/pull/1 | Nix flake, `.envrc`, dev shell, this file | - | never (fork setup) |
| https://github.com/tomsozolins/jira-cli/pull/1 | Go dependencies at their latest versions (`go get -u -t ./...`) | - | upstream `go.mod` has the same or newer versions |
| https://github.com/tomsozolins/jira-cli/pull/4 | `jira issue worklog list`, `edit`, `delete` | https://github.com/ankitpokhrel/jira-cli/pull/908 | upstream has worklog list, edit, and delete |
| https://github.com/tomsozolins/jira-cli/pull/5 | `jira issue comment edit`, `delete`; refuse comments of other users | https://github.com/ankitpokhrel/jira-cli/issues/975 (closed by a non-maintainer; no upstream change) | upstream can edit and delete comments and refuses comments of other users |
| https://github.com/tomsozolins/jira-cli/pull/9 | Markdown conversion keeps issue keys and plain hyphens unescaped | https://github.com/ankitpokhrel/jira-cli/issues/843 (open), https://github.com/ankitpokhrel/jira-cli/issues/897 (closed as not planned; no upstream change) | upstream keeps issue keys such as `PROJECT-123` unescaped |
| https://github.com/tomsozolins/jira-cli/pull/11 | glamour v2, with light/dark style and color support from the terminal | - | upstream uses glamour v2 |
