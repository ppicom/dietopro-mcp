# Release guide

The public interface covers the six MCP tool names and their input and output
schemas, CLI commands, configuration keys and token file format. Use a
Conventional Commit subject locally and for the PR title. For example,
`fix(plan): preserve zero quantities`. Keep the release description useful to a
patient reading the changelog. GitHub uses the PR title for the squash commit.

## Version policy

The first tag is `v0.1.0`. git-cliff reads the history since the last reachable
stable tag, skipping merges. The highest eligible bump wins.

| Subject or footer | Before 1.0 | From 1.0 |
| --- | --- | --- |
| `feat:` | Minor | Minor |
| `fix:`, `perf:` or `chore(deps):` | Patch | Patch |
| `!` before the colon or a `BREAKING CHANGE:` footer | Minor | Major |
| Other accepted subjects | No release by themselves | Same |

For breaking changes, use `!` in the PR title and put migration instructions
in a `BREAKING CHANGE:` footer at the end of the PR description. Check the
squash message before merging. Moving to 1.0 requires a separate decision
and an explicit policy change. Never replace published tags or assets.

## Local preview

Use a clean checkout with full history and tags. Install Git, Make, mise,
Python 3.9 or later, curl and a C compiler. Review the project before running
`mise trust`. Fetch tags before building.

```sh
git fetch origin --tags
make setup
make release-tools
make release-preview
```

The preview reads the commit at HEAD. It creates a temporary clone, tags
only that clone and runs GoReleaser with publishing disabled. Look under
`dist/<commit>/` for the candidate JSON, proposed changelog, diff, notes,
four archives and SHA256SUMS. The command needs network access for the
vulnerability database. It never uses Dietopro credentials. Use `make scan`
to run only the four vulnerability scans.

The preview checks archive contents and target metadata. It tests the CLI
version and MCP handshake and lists the six tools on the native architecture.
Run a preview on another supported host to exercise its native executable.
A pre-merge preview describes the PR head. Preview master again after a
squash merge since the commit, notes and checksums can change.

## One-time GitHub setup after merge

1. Save current settings and branch rules for rollback. Wait for successful
   `check` and `title` jobs on a PR before making them required. Allow squash
   merging only. Choose the PR title and description as the squash message.
   Enable auto-merge. Require PRs and up-to-date branches for master, with
   both checks from GitHub Actions. Do not give the release app a bypass.
2. Enable the dependency graph, Dependabot alerts and security updates.
   Set repository variable `DEPENDABOT_AUTOMERGE=true` only once the rules
   are active. Dependabot checks Go modules and GitHub Actions at 06:00
   Monday in Europe/Madrid. Security fixes may arrive sooner.
3. Create a GitHub App installed only on this repository. Grant contents
   and pull requests read/write and checks read. It needs no webhook.
   Set Actions variable `RELEASE_APP_ID` and Actions secret
   `RELEASE_APP_PRIVATE_KEY`. Enter the key in GitHub's secret settings.
   Never store it in the checkout or PR. The app creates the changelog PR
   so normal checks run. Its short-lived token is created only for publication.
4. Leave `RELEASE_SCHEDULE` unset through the first publication.

The dependency workflow reads only trusted code from the default branch.
It checks the author, signed commit, source repository, exact head and
changed lines. Compatible patch and minor updates may merge after CI.
Major updates, Go toolchain changes, minor upgrades of 0.x packages,
unrecognized pins, unverified groups and ambiguous diffs require review.
A stale branch may need a Dependabot rebase. Keep bot titles in the form
`chore(deps): ...` so these changes trigger patch releases.

## First publication and urgent releases

1. In GitHub Actions select **Release**, **Run workflow**, branch `master`,
   mode `preview`. Review the summary and download the preview artifact.
   Verify the tag, source SHA, changes, checksums and test results. Confirm
   there is no existing GitHub release or tag with the proposed name.
2. After approval, run **Release** manually with mode `publish`, the full
   reviewed master SHA and expected tag including `v`. A stale revision
   requires another preview. This is the same procedure for urgent fixes.
3. The workflow opens a changelog-only PR, waits for checks, squash merges
   and verifies the parent and changed file. It repeats the checks and build
   at that exact commit. The resulting archives can differ from the preview
   because their source revision changed. It uploads a draft, compares all
   downloaded files with the final build and verifies the tag and public
   assets. Check the public download and run the installed binary's version
   command. Confirm the notes match the committed changelog.
4. After v0.1.0 succeeds, set `RELEASE_SCHEDULE=true`. The next preview
   should skip if nothing qualifies. Thursday scans start at 06:00 and
   publication at 08:00 Europe/Madrid. GitHub can delay scheduled jobs.
   Every release repeats the scan on its own candidate. An unavailable
   scan or reachable finding blocks publication.

## Recovery and rollback

Disable `RELEASE_SCHEDULE` before investigating a failed publish. Inspect
the Actions log, exact head, release PR and GitHub release page. A retry can
reuse the same pending changelog if its base and contents still match.
If master moved, review a fresh preview and close obsolete PRs. If the
changelog already merged, preview the new SHA before retrying.

An existing draft or tag blocks normal publication. Verify the app author,
target SHA, tag, notes and downloaded files against the final build and
SHA256SUMS. If necessary rebuild at the exact changelog commit in an isolated
checkout. Resolve any mismatch before manually completing an unpublished
draft. Do not move a tag. After publication, fix a bad binary with a new
patch version and advise users to install the previous verified version.

To withdraw automation, disable both variables, cancel pending auto-merges,
disable the workflows and revoke the release app. Restore saved rules before
removing required checks, then revert the automation PR.
