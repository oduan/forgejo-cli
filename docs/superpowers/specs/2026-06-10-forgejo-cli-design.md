# Forgejo CLI Design

## Summary

Build `forgejo`, a Go-based command-line client for Forgejo. The CLI exposes human-oriented resource commands while using Swagger/OpenAPI metadata to keep command coverage complete for the selected API areas.

The first implementation covers these API tags:

- `notification`
- `organization`
- `package`
- `issue`
- `repository`
- `user`

The CLI must never hardcode a Forgejo service address. Users configure the service address and access token locally before making API calls.

## Goals

- Provide a single `forgejo` binary implemented in Go.
- Expose resource-first commands such as `forgejo issue ...`, `forgejo repo ...`, and `forgejo user ...`.
- Cover all operations from the selected API tags using a generated command registry.
- Support local configuration for `base_url` and `access_token`.
- Authenticate requests with `Authorization: token <access-token>`.
- Output JSON by default so both humans and AI agents can consume results predictably.
- Include a reusable agent skill in the repository.
- Document skill installation for Claude Code, Codex, OpenClaw, Craft Agent, and generic agents.
- Add CI for tests/builds and tag-triggered release publishing.

## Non-Goals

- Do not implement every Forgejo API tag in the first version.
- Do not store or document a default Forgejo service address.
- Do not implement an `api` top-level command as the primary user interface.
- Do not add interactive OAuth or browser-based authentication.
- Do not create table or YAML output in the first version.

## Command Model

Top-level commands:

```text
forgejo config ...
forgejo notification ...
forgejo org ...
forgejo organization ...
forgejo package ...
forgejo issue ...
forgejo repo ...
forgejo repository ...
forgejo user ...
```

`org` aliases `organization`. `repo` aliases `repository`.

Resource commands use this shape:

```text
forgejo <resource> <action> [path-args...] [--query key=value] [--body @file.json] [--body-json '{...}']
```

Examples use placeholders only:

```bash
forgejo config set-url <forgejo-base-url>
forgejo config set-token <access-token>
forgejo user current
forgejo repo get <owner> <repo>
forgejo issue list <owner> <repo> --query state=open
forgejo issue create <owner> <repo> --body @issue.json
forgejo notification list --query status-types=unread
forgejo package get <owner> <type> <name> <version>
```

## Configuration

The configuration file stores:

```json
{
  "base_url": "<forgejo-base-url>",
  "access_token": "<access-token>"
}
```

Commands:

```text
forgejo config set-url <forgejo-base-url>
forgejo config get-url
forgejo config set-token <access-token>
forgejo config get-token
forgejo config unset-token
forgejo config path
```

The default config path follows the user config directory for the OS, under a `forgejo-cli` application directory. Tests must be able to override the config path through an environment variable.

## Architecture

```text
cmd/forgejo/main.go
internal/cli        command parsing and help rendering
internal/config     config path, load, save, token masking
internal/httpclient authenticated HTTP request execution
internal/registry   generated command metadata and lookup
internal/execute    argument binding, URL building, body/query handling
internal/output     JSON output and error formatting
internal/swagger    generator input and code generation tool
skills/forgejo-cli  reusable AI-agent skill
.github/workflows   CI and release automation
```

The generated registry is the source of truth for the selected API commands. It stores resource, action, HTTP method, path template, path parameters, query parameter names, body support, and operation ID.

## Implementation Principles

- Use test-driven development for all production behavior: write a focused failing test first, run it and confirm the expected failure, implement the smallest code needed to pass, then refactor while tests stay green.
- Keep modules small and purpose-specific. Each internal package should expose a narrow interface and hide implementation details.
- Prefer explicit dependencies over globals. Code that touches config files, stdin/stdout, HTTP, or environment variables should be testable through injected paths, readers, writers, clients, or environment lookup functions.
- Keep generated code separate from hand-written code. Generated registry data can be large; behavior around lookup, binding, and execution must remain in small hand-written packages with direct unit tests.
- Use Go standard-library conventions where practical: `context.Context` for HTTP execution, `errors.Is`/`errors.As` or wrapped errors for diagnostics, table-driven tests for parsing and binding, and `httptest.Server` for HTTP behavior.
- Avoid unnecessary dependencies. Add third-party packages only when they materially improve CLI parsing, release quality, or maintainability.
- Make command behavior deterministic. Tests should not require a real Forgejo server, network access, a user home directory, or a real access token.

## Swagger-Driven Command Registry

A generator reads a Swagger 2.0 document and emits `internal/registry/generated.go`.

Generation rules:

- Include operations tagged `notification`, `organization`, `package`, `issue`, `repository`, or `user`.
- Convert `organization` to primary command `organization` with alias `org`.
- Convert `repository` to primary command `repository` with alias `repo`.
- Prefer concise action names for common operations: `get`, `list`, `create`, `edit`, `delete`, `search`, `current`.
- Use operation-derived fallback names for long-tail operations to avoid collisions.
- Preserve each original `operationId` for traceability.
- Detect collisions during generation and fail with a clear error.

The generated command list is committed to the repository so users can build without network access.

## Request Execution

Execution flow:

1. Parse top-level resource and action.
2. Look up the command metadata in the registry.
3. Bind positional path arguments to path parameters.
4. Parse repeated `--query key=value` flags.
5. Read request body from `--body @file`, `--body -`, or `--body-json` when provided.
6. Load config and require `base_url` plus `access_token`.
7. Build URL by combining `base_url` with the operation path.
8. Send HTTP request with `Authorization: token <access-token>`.
9. Print response JSON as formatted JSON when possible; otherwise print raw response text.
10. Return non-zero exit status for non-2xx responses.

## Error Handling

- Missing config file: explain how to run `forgejo config set-url` and `forgejo config set-token`.
- Missing token: explain how to set a token without printing any existing secret.
- Missing URL: explain how to set the service address.
- Unknown command: show the nearest available resource/action if possible.
- Missing path argument: show the exact expected positional argument list.
- Invalid `--query`: require `key=value`.
- Invalid body file: show file path and OS error.
- Non-2xx HTTP response: print status code and response body.
- JSON formatting failure: fall back to raw body, not an error.

## README

README content:

- What the project is.
- Install from source with Go.
- Download release assets from GitHub Releases.
- Configure URL and token with placeholders.
- Use resource commands with examples.
- Explain generated command coverage and `--query` / `--body` usage.
- Provide AI-agent skill installation instructions using the repository URL.
- Avoid embedding any concrete Forgejo service address.

## AI-Agent Skill

Repository path:

```text
skills/forgejo-cli/SKILL.md
```

The skill teaches agents to:

- Prefer the `forgejo` CLI for Forgejo access.
- Check CLI availability before use.
- Check configuration with `forgejo config get-url` and token presence before API calls.
- Never reveal tokens.
- Use resource commands for users, repositories, issues, notifications, organizations, and packages.
- Use `--query`, `--body`, and `--body-json` for complex requests.
- Summarize JSON results for the user.
- Avoid hardcoded service addresses.

README must give generic installation guidance for agents. Generic agents should copy `skills/forgejo-cli` into their supported skill directory, commonly a project-level `.agents/skills/forgejo-cli` directory when no platform-specific path is known.

## CI/CD

GitHub Actions workflows:

- CI on push and pull request:
  - `go test ./...`
  - `go vet ./...`
  - build the `forgejo` binary
- Release on `v*` tags only:
  - build Linux, macOS, and Windows binaries
  - package archives
  - create a GitHub Release
  - upload release assets

## Testing Strategy

Use strict TDD for implementation. No production behavior should be added until a test has first failed for the intended reason.

For each behavior:

1. Write one focused failing test.
2. Run the targeted test and confirm it fails because the behavior is missing.
3. Implement the smallest production change that can pass the test.
4. Re-run the targeted test and confirm it passes.
5. Run the relevant package tests before moving to the next behavior.
6. Refactor only while tests remain green.

Core tests:

- Config path override, load, save, token masking, and unset.
- Command registry lookup and alias behavior.
- Path argument binding and missing-argument errors.
- Query parsing for repeated `--query key=value` flags.
- Body loading from file, stdin, and inline JSON.
- Authenticated HTTP client header behavior using `httptest.Server` or a custom `http.RoundTripper`.
- Non-2xx HTTP error handling.
- CLI command examples through subprocess or command runner tests.
- Generator behavior for selected tags, aliases, collision detection, and generated operation coverage.
- Skill file structure and README installation instructions.

Preferred test style:

- Use table-driven tests for parsers, binders, registry lookup, URL construction, and output formatting.
- Use temporary directories for config tests.
- Use in-memory readers and writers for command tests.
- Avoid tests that depend on network access, user-specific config, or real access tokens.

## Security Considerations

- Never print tokens unless the user explicitly runs `config get-token`.
- Do not include token values in error messages.
- Do not commit generated user config.
- Do not hardcode or document any real Forgejo service address.
- Use placeholder service URLs in examples.

## Acceptance Criteria

- Every new production behavior has a test that was observed failing before implementation.
- `go test ./...` passes.
- `go vet ./...` passes.
- `go build ./cmd/forgejo` succeeds.
- Internal packages remain modular: config, registry, execution, HTTP, output, CLI wiring, and generator concerns are separated.
- CLI can set URL and token in a config file.
- CLI can execute selected resource commands via generated metadata.
- All selected API-tag operations are present in the registry.
- README documents human usage and generic agent skill installation.
- `skills/forgejo-cli/SKILL.md` exists and is valid markdown with skill frontmatter.
- GitHub Actions CI and release workflows exist.
- No code or documentation contains a concrete Forgejo service address.
