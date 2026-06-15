---
title: "CLI"
description: "Every command, argument, and flag."
weight: 10
---

```
zhihu <command> [arguments] [flags]
```

Run `zhihu <command> --help` for the full flag list on any command.

## Commands

### Open (no cookie required)

| Command | What it reads |
|---------|--------------|
| `zhihu hot` | Zhihu hot list (热榜) |
| `zhihu suggest <query...>` | Search autocomplete suggestions |

### Gated (requires `--cookie` or `ZHIHU_COOKIE`)

| Command | Arguments | What it reads |
|---------|-----------|--------------|
| `zhihu question <id-or-url>` | Question id or URL | Question metadata and detail |
| `zhihu answers <id-or-url>` | Question id or URL | Answers list |
| `zhihu answer <id-or-url>` | Answer id or URL | One answer |
| `zhihu article <id-or-url>` | Article id or URL | Column article |
| `zhihu user <token-or-url>` | url_token, @handle, or profile URL | User profile |
| `zhihu search <query...>` | Search terms | Mixed question/answer/article/user results |

### Infrastructure

| Command | What it does |
|---------|-------------|
| `zhihu serve [--addr]` | Serve all operations over HTTP as NDJSON |
| `zhihu mcp` | Run as an MCP server over stdio |
| `zhihu version` | Print version and exit |

## ID and URL forms

Each command accepts a bare numeric id or a full URL:

| Command | Bare id | URL forms |
|---------|---------|-----------|
| `question` | `20010423` | `zhihu.com/question/20010423` |
| `answers` | `20010423` | `zhihu.com/question/20010423` |
| `answer` | `1234567` | `zhihu.com/answer/1234567`, `zhihu.com/question/N/answer/1234567` |
| `article` | `111222` | `zhuanlan.zhihu.com/p/111222`, `zhihu.com/p/111222` |
| `user` | `zhangsan` | `zhihu.com/people/zhangsan`, `@zhangsan` |

## Command-specific flags

| Command | Flag | Default | Description |
|---------|------|---------|-------------|
| `answers` | `--offset` | 0 | Skip this many answers before returning |
| `search` | `--offset` | 0 | Skip this many results before returning |

## Global flags

These are shared by every command:

| Flag | Default | Description |
|------|---------|-------------|
| `-o, --output` | `table` | Output format: `table`, `list`, `markdown`, `json`, `jsonl`, `csv`, `tsv`, `url`, `raw` |
| `--fields` | all | Comma-separated field names to include |
| `--template` | — | Go text/template applied per record |
| `--no-header` | false | Omit the header row in table/csv output |
| `-n, --limit` | varies | Stop after N records (0 = command default) |
| `--rate` | 200ms | Minimum delay between requests |
| `--retries` | 3 | Retry attempts on 429 or 5xx |
| `--timeout` | 30s | Per-request HTTP timeout |
| `--data-dir` | — | Override data/cache directory |
| `--no-cache` | false | Bypass on-disk cache |
| `-q, --quiet` | false | Suppress progress messages on stderr |
| `-v, --verbose` | false | Enable verbose logging |
| `--color` | auto | Color output: `auto`, `always`, `never` |
| `--dry-run` | false | Show what would be fetched without fetching |
| `--db` | — | Tee records into a SQLite file or Postgres URL |
| `--profile` | — | Config profile name |
| `--cookie` | — | Zhihu z_c0 session cookie (env: `ZHIHU_COOKIE`) |

## Exit codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | Unexpected runtime error |
| 2 | Usage error (wrong flags or arguments) |
| 3 | Resource not found |
| 4 | Auth required — set `--cookie` or `ZHIHU_COOKIE` |
| 5 | Resource not found (API 404) |
