---
title: "Introduction"
description: "What zhihu is and how it is put together."
weight: 10
---

`zhihu` reads [Zhihu](https://www.zhihu.com) (知乎), China's largest Q&A
platform, and prints clean records you can pipe into the rest of your tools. It
is a single pure-Go binary with nothing to sign up for and nothing to run
alongside it.

## Two tiers of access

| Tier | Commands | What you need |
|------|----------|---------------|
| Open | `hot`, `suggest` | Nothing (Android UA trick) |
| Gated | `question`, `answers`, `answer`, `article`, `user`, `search` | Zhihu session cookie (`z_c0`) |

The hot list and autocomplete work because the Zhihu Android app API does not
require a signed session for those endpoints. The client identifies itself as
the Zhihu Android app with a specific `User-Agent` and `x-app-za` header, and
the API obliges.

For everything else you need to be logged in. The `z_c0` cookie from your
browser session is the key. Pass it as `--cookie` or set `ZHIHU_COOKIE`.

## What zhihu cleans up

- **HTML** — Zhihu API returns rich HTML in content fields. `zhihu` strips all
  tags so each record is one clean line. `br` variants become a space so joined
  sentences stay readable.
- **Timestamps** — Zhihu uses Unix seconds. `zhihu` converts them to UTC
  `"2006-01-02 15:04:05"` strings.
- **Gender** — The API returns an int (1=male, 0=female, -1=unknown). `zhihu`
  converts it to a readable string.

## How it is built

- A **library package** (`zhihu/`) holds the HTTP client, typed data models,
  and API methods. It paces requests, sets headers, retries on transient
  failures, and maps errors to typed sentinel values.
- **Operations** (`zhihu/ops.go`) register each command once on the
  [any-cli/kit](https://github.com/tamnd/any-cli) framework. Each declaration
  becomes a CLI command, an HTTP route, an MCP tool, and a resource-URI type.
- A thin **`cmd/zhihu`** hands the assembled app to `kit.Run`.

## One operation, multiple surfaces

```bash
zhihu hot                          # the CLI command
zhihu serve --addr :7777           # GET /v1/hot returns NDJSON
zhihu mcp                          # the hot tool, over stdio
ant get zhihu://question/20010423  # URI dereference via ant host
```

Next: [install it](/getting-started/installation/), then take the
[quick start](/getting-started/quick-start/).
