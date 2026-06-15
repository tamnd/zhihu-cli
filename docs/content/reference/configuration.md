---
title: "Configuration"
description: "Environment variables, cookie setup, and defaults."
weight: 20
---

## Session cookie

Gated commands (question, answers, answer, article, user, search) need your
Zhihu session cookie.

```bash
export ZHIHU_COOKIE="your_z_c0_value"
```

Or pass it per command:

```bash
zhihu question 20010423 --cookie "your_z_c0_value"
```

### Getting the z_c0 value

1. Open https://www.zhihu.com in Chrome and log in.
2. Press **F12** to open DevTools.
3. Go to **Application** → **Cookies** → `www.zhihu.com`.
4. Find the cookie named `z_c0` and copy its **Value** field.

The value may start with `2|1:0|10:` — copy the entire string. `zhihu`
accepts it with or without the `z_c0=` prefix.

## Defaults

| Setting | Default | Override flag | Override env |
|---------|---------|---------------|--------------|
| Request rate | 200ms between requests | `--rate` | `ZHIHU_RATE` |
| Request timeout | 30s | `--timeout` | `ZHIHU_TIMEOUT` |
| Retry attempts | 3 | `--retries` | `ZHIHU_RETRIES` |
| Output format | `table` | `-o / --output` | — |
| Cookie | (none) | `--cookie` | `ZHIHU_COOKIE` |

## Environment variables

Every flag has an environment fallback in the form `ZHIHU_<FLAG>` with dashes
replaced by underscores:

```bash
export ZHIHU_RATE=500ms      # same as --rate 500ms
export ZHIHU_RETRIES=5       # same as --retries 5
export ZHIHU_TIMEOUT=60s     # same as --timeout 60s
export ZHIHU_OUTPUT=jsonl    # same as -o jsonl
export ZHIHU_QUIET=true      # same as -q
```

Flags win over environment variables, which win over the built-in defaults.

## Data directory

Caches and any record store live under one data directory, chosen in this order:

1. `--data-dir`
2. `ZHIHU_DATA_DIR`
3. `$XDG_DATA_HOME/zhihu`
4. `~/.local/share/zhihu`

## Storing records

`--db` tees every emitted record into a SQLite file as a side effect of
reading. A session fills a local database without a separate import step:

```bash
zhihu hot --db zhihu.db
zhihu answers 20010423 --db zhihu.db
# query later:
sqlite3 zhihu.db "SELECT title, votes FROM answers ORDER BY votes DESC LIMIT 5"
```
