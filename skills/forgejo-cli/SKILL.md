---
name: forgejo-cli
description: Use when an agent needs to read or manage Forgejo users, repositories, issues, notifications, organizations, or packages through the local forgejo CLI
---

# Forgejo CLI

Use the local `forgejo` command to access Forgejo. Do not hardcode service addresses. Do not reveal access tokens.

## Before API access

1. Check that the CLI is installed:

   ```bash
   forgejo --help
   ```

2. Check that a service URL is configured:

   ```bash
   forgejo config get-url
   ```

3. Check whether a token is configured only when needed:

   ```bash
   forgejo config token-status
   ```

   The command prints only `configured` or `missing`. Treat tokens as secret. Do not paste them into chat, logs, files, or summaries.

## Common commands

```bash
forgejo user current
forgejo repo get <owner> <repo>
forgejo issue list <owner> <repo> --query state=open
forgejo notification list
forgejo org list
forgejo package list <owner>
```

## Request options

Use repeated query flags for query parameters. For list/search commands that can return many items, always request explicit pages:

```bash
forgejo issue list <owner> <repo> --query state=open --query page=1 --query limit=50
```

Do not assume the first page contains all results. If the user asks for all matching items, request page 1, page 2, and so on until a page returns fewer items than `limit` or the API indicates there are no more results.

Before fetching large lists, decide which fields are needed. If you do not know the response fields, inspect them without making an API request:

```bash
forgejo issue list --fields-help
```

Use `--fields` to fetch only the fields needed for the current task:

```bash
forgejo issue list <owner> <repo> --query page=1 --query limit=50 --fields title
forgejo issue list <owner> <repo> --query page=1 --query limit=50 --fields number,title,state,updated_at
```

Do not fetch `body` in issue lists unless the user explicitly needs issue bodies or the current task requires them. Fetch issue detail only when you have identified a specific issue that needs body text, comments, or full metadata.

Use JSON files for request bodies:

```bash
forgejo issue create <owner> <repo> --body @issue.json
```

Use inline JSON only for small, non-secret payloads:

```bash
forgejo issue create <owner> <repo> --body-json '{"title":"Example"}'
```

## Output handling

The CLI prints JSON by default. Read the JSON, summarize the relevant fields for the user, and keep raw output available when the user asks for exact data.

## Safety rules

- Never expose tokens.
- Never invent a service URL.
- Ask the user to run `forgejo config set-url <forgejo-base-url>` when no URL is configured.
- Ask the user to run `forgejo config set-token <access-token>` when no token is configured.
- Prefer resource commands over raw HTTP tools for Forgejo access.
