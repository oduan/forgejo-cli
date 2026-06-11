# Final Review Fixes

## RED

Command:

```bash
go test ./internal/cli ./internal/docs -run 'Test.*(Help|Token|README|Skill)' -v
```

Observed expected failures before implementation:

- `TestRunShowsHelpWithHelpFlags`: `--help` and `-h` returned exit code 1 instead of 0.
- `TestConfigHelpListsSubcommands`: `token-status` missing from config help.
- `TestConfigTokenStatusReportsMissingAndConfiguredWithoutLeakingToken`: `token-status` was unknown.
- `TestSkillFileDocumentsGenericForgejoCLIUsage`: skill did not mention `forgejo config token-status` and still recommended `get-token`.
- `TestREADMEContainsHumanAndAgentUsage`: README did not mention `forgejo config token-status`.

## GREEN / Verification

Commands run after implementation:

```bash
go test ./internal/cli ./internal/docs -run 'Test.*(Help|Token|README|Skill)' -v
go test ./... -count=1
go vet ./...
go build ./cmd/forgejo
```

Results:

- Targeted tests passed.
- Full test suite passed.
- `go vet ./...` exited 0 with no output.
- `go build ./cmd/forgejo` exited 0 with no output.

## Changes

- Added root `forgejo --help` and `forgejo -h` handling that prints root usage to stdout and returns 0.
- Added `forgejo config token-status`, printing only `configured` or `missing`.
- Updated config help to include `token-status`.
- Updated README and `skills/forgejo-cli/SKILL.md` to use `forgejo config token-status` for agent token checks.
- Kept `forgejo config get-token` behavior intact for explicit human secret reveal.

## Commit

Commit SHA: recorded in final response after commit creation.
