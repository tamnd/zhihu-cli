# zhihu

[![CI](https://github.com/tamnd/zhihu-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/tamnd/zhihu-cli/actions/workflows/ci.yml)
[![Release](https://github.com/tamnd/zhihu-cli/actions/workflows/release.yml/badge.svg)](https://github.com/tamnd/zhihu-cli/releases)
[![Go Reference](https://pkg.go.dev/badge/github.com/tamnd/zhihu-cli.svg)](https://pkg.go.dev/github.com/tamnd/zhihu-cli)
[![Go Report Card](https://goreportcard.com/badge/github.com/tamnd/zhihu-cli)](https://goreportcard.com/report/github.com/tamnd/zhihu-cli)
[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)

A command line for Zhihu (知乎). Read the hot list and search suggestions
without an account. Fetch question detail, answers, articles, and user profiles
with a session cookie.

One pure-Go binary. No API key. Output pipes cleanly into `jq`, `grep`, and
the rest of your tools.

> **Not affiliated with Zhihu or Zhihu Inc.**

## Install

```bash
go install github.com/tamnd/zhihu-cli/cmd/zhihu@latest
```

Or grab a prebuilt binary from the [releases](https://github.com/tamnd/zhihu-cli/releases):

```bash
# macOS arm64
curl -L https://github.com/tamnd/zhihu-cli/releases/latest/download/zhihu_latest_darwin_arm64.tar.gz | tar xz

# Linux amd64
curl -L https://github.com/tamnd/zhihu-cli/releases/latest/download/zhihu_latest_linux_amd64.tar.gz | tar xz
```

Or run the container image:

```bash
docker run --rm ghcr.io/tamnd/zhihu:latest --help
```

## Commands

| Command | What it reads | Cookie required |
|---------|--------------|-----------------|
| `zhihu hot` | Hot list (热榜) | No |
| `zhihu suggest <query>` | Autocomplete suggestions | No |
| `zhihu question <id>` | Question detail (问题) | Yes |
| `zhihu answers <id>` | Answers to a question (回答列表) | Yes |
| `zhihu answer <id>` | One answer (单条回答) | Yes |
| `zhihu article <id>` | Column article (文章) | Yes |
| `zhihu user <token>` | User profile (用户) | Yes |
| `zhihu search <query>` | Search results (搜索) | Yes |

## Usage

```bash
# Hot list, table output (default)
zhihu hot

# Hot list, JSON — pipe into jq
zhihu hot -o json | jq '.[].title'

# Hot list, top 5 only
zhihu hot -n 5

# Autocomplete
zhihu suggest 人工智能

# Question detail (requires cookie)
zhihu question 20010423 --cookie "$ZHIHU_COOKIE"
zhihu question https://www.zhihu.com/question/20010423

# Answers to a question (default 20)
zhihu answers 20010423
zhihu answers 20010423 -n 5 -o jsonl

# Single answer
zhihu answer 1234567

# Column article
zhihu article 111222
zhihu article https://zhuanlan.zhihu.com/p/111222

# User profile
zhihu user zhangsan
zhihu user @zhangsan
zhihu user https://www.zhihu.com/people/zhangsan

# Search
zhihu search 如何学习 Go 语言
zhihu search 量子计算 -n 10 -o jsonl
```

## Cookie setup

Gated commands (question, answers, answer, article, user, search) need your
Zhihu session cookie. Get the `z_c0` value from DevTools:

1. Open https://www.zhihu.com in Chrome and log in.
2. Open DevTools (F12) → Application → Cookies → `www.zhihu.com`.
3. Find `z_c0` and copy its value.
4. Pass it via flag or environment variable:

```bash
export ZHIHU_COOKIE="your_z_c0_value_here"
zhihu question 20010423
```

Or pass it inline:

```bash
zhihu question 20010423 --cookie "your_z_c0_value_here"
```

## Global flags

All commands share these flags (auto-wired by the kit framework):

| Flag | Default | Description |
|------|---------|-------------|
| `-o, --output` | `table` | Output format: `table`, `list`, `markdown`, `json`, `jsonl`, `csv`, `tsv`, `url`, `raw` |
| `--fields` | all | Comma-separated field names to include |
| `--template` | — | Go template for custom output lines |
| `--no-header` | false | Suppress table header |
| `-n, --limit` | varies | Max records to return |
| `--rate` | 200ms | Minimum delay between requests |
| `--retries` | 3 | Max retry attempts on failure |
| `--timeout` | 30s | HTTP request timeout |
| `--data-dir` | — | Cache directory |
| `--no-cache` | false | Skip cached results |
| `-q, --quiet` | false | Suppress progress output |
| `-v, --verbose` | false | Verbose logging |
| `--color` | auto | Color output: `auto`, `always`, `never` |
| `--dry-run` | false | Print what would be fetched |
| `--db` | — | SQLite database path |
| `--profile` | — | Config profile name |
| `--cookie` | — | Zhihu z_c0 session cookie (env: `ZHIHU_COOKIE`) |

## Output formats

```bash
zhihu hot -o table     # aligned columns (default in terminal)
zhihu hot -o json      # JSON array
zhihu hot -o jsonl     # one JSON object per line (best for pipes)
zhihu hot -o csv       # comma-separated
zhihu hot -o tsv       # tab-separated
zhihu hot -o url       # just the URLs, one per line
zhihu hot -o markdown  # markdown table
zhihu hot -o list      # key: value pairs
zhihu hot -o raw       # raw JSON from the API
```

## Exit codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | Unexpected error |
| 2 | Usage error (wrong flags or arguments) |
| 3 | Not found |
| 4 | Auth required (pass --cookie or set ZHIHU_COOKIE) |
| 5 | Resource not found |

## How it works

The hot list and suggest commands use the Zhihu Android app User-Agent
(`com.zhihu.android/Futurism/6.1.0`) plus the `x-app-za` header. This
identifies the client as the Android app, which bypasses the signing
requirements that the desktop web uses. No login needed.

For gated endpoints (questions, answers, articles, users, search), the client
sends the `z_c0` session cookie as both a `Cookie` header and an
`Authorization: Bearer` token. The v4 API also receives an `x-api-version:
3.0.40` header on every request.

Timestamps come back as Unix seconds and are normalized to UTC
`"2006-01-02 15:04:05"`. HTML content is stripped of tags so each record is
one clean line.

## As a library / resource-URI driver

`zhihu` registers a `zhihu` domain the way `database/sql` handles drivers.
A host enables it with one blank import:

```go
import _ "github.com/tamnd/zhihu-cli/zhihu"
```

Then [ant](https://github.com/tamnd/ant) (or any program that links the
package) addresses Zhihu as `zhihu://` URIs without knowing anything about the
API:

```bash
ant get zhihu://question/20010423
ant ls  zhihu://question/20010423
ant url zhihu://article/111222
```

## Development

```
cmd/zhihu/   thin main
cli/         kit App assembly, --cookie flag
zhihu/       library: HTTP client, data models, operations, domain driver
docs/        tago documentation site
```

```bash
make build    # ./bin/zhihu
make test     # go test ./...
make vet      # go vet ./...
```

## License

Apache-2.0. See [LICENSE](LICENSE).
