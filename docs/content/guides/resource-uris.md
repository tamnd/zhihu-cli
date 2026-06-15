---
title: "Resource URIs"
description: "Use zhihu as a database/sql-style driver so a host program can address Zhihu content as zhihu:// URIs."
weight: 20
---

`zhihu` is a command line, but the `zhihu` Go package also works as a driver
so a host program can address Zhihu content through `zhihu://` URIs without
knowing anything about how the data is fetched.

The host that does this today is [ant](https://github.com/tamnd/ant), a single
binary that puts one URI namespace over a family of site tools.

## Mounting the driver

A host enables the driver with one blank import, the same way a Go program
imports a `database/sql` driver:

```go
import _ "github.com/tamnd/zhihu-cli/zhihu"
```

The package's `init` registers the `zhihu` domain. The standalone `zhihu`
binary is unaffected.

## Addressable record types

Each resolver operation in `zhihu/ops.go` is a URI authority:

| URI | Record type |
|-----|-------------|
| `zhihu://question/<id>` | question metadata |
| `zhihu://answers/<question-id>` | answer list for a question |
| `zhihu://answer/<id>` | single answer |
| `zhihu://article/<id>` | column article |
| `zhihu://user/<url_token>` | user profile |
| `zhihu://search/<query>` | search results |

```bash
ant get  zhihu://question/20010423       # question record as JSON
ant cat  zhihu://answer/1234567          # answer body text
ant url  zhihu://article/111222          # the live zhihu.com URL
ant resolve https://www.zhihu.com/question/20010423  # pasted link → URI
```

## Passing the cookie

All gated commands need a `z_c0` cookie. Set it once:

```bash
export ZHIHU_COOKIE=<your z_c0 value>
ant get zhihu://question/20010423
```

Or pass it per-call:

```bash
ant get zhihu://question/20010423 --zhihu.cookie <value>
```

## Resolving pasted links

`Classify` in `zhihu/domain.go` maps any `zhihu.com` URL to its URI type and
id, so a host can accept plain web links:

```bash
ant resolve "https://www.zhihu.com/question/20010423/answer/678901"
# → zhihu://answer/678901

ant resolve "https://zhuanlan.zhihu.com/p/111222"
# → zhihu://article/111222
```

## Walking the graph

List operations emit records that are themselves addressable:

```bash
ant ls zhihu://answers/20010423     # answer stubs, each a URI
ant export zhihu://answers/20010423 --to ./answers/
```

`ant export --follow` can walk `kit:"link"` edges across tools when a
field in one record points at another site's URI scheme.

## Why the binary and the driver share the same code

Each operation is defined once with `kit.Handle`. The same handler answers
`zhihu question 20010423` on the command line and `ant get
zhihu://question/20010423` through the driver. There is no second
implementation to keep in step.

See [extend zhihu-cli](/guides/adding-a-command/) for how to add a new
surface.
