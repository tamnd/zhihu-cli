---
title: "Troubleshooting"
description: "The handful of things that trip people up, and how to fix each one."
weight: 40
---

## Exit code 4: auth required

A gated command (question, answers, answer, article, user, search) returned
exit 4. You need to supply your Zhihu session cookie:

```bash
export ZHIHU_COOKIE="your_z_c0_value"
zhihu question 20010423
```

See [Getting the z_c0 value](/reference/configuration/#getting-the-z_c0-value)
for the DevTools walkthrough.

## Getting 429 or rate limit errors

Zhihu rate-limits like any public site. `zhihu` already paces requests and
retries on 429 and 5xx, but a sustained burst still triggers limits. Raise
the delay with `--rate` and reduce parallel invocations:

```bash
zhihu hot --rate 1s
zhihu answers 20010423 --rate 500ms --retries 5
```

## Question/answer content is truncated or empty

The Zhihu API requires an `include` parameter listing which fields to return.
`zhihu` sets the right `include` on every request. If content fields are empty,
it usually means the endpoint returned a partial response — retry or check that
your cookie is still valid.

## Cookie expired or invalidated

Zhihu session cookies expire, especially after a password change or a logout
on another device. If you see exit 4 on a command that previously worked, your
`z_c0` cookie has expired. Go through the DevTools flow again to get a fresh
value.

## The binary is not on your PATH

`go install` puts the binary in `$(go env GOPATH)/bin` (usually `~/go/bin`).
A release archive leaves it wherever you unpacked it. Add the right directory
to your `PATH`:

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

See [installation](/getting-started/installation/) for the full options.

## Seeing what zhihu actually sent

`-v` adds per-request detail to stderr so you can see the URLs and responses:

```bash
zhihu hot -v 2>&1 | head -20
```

## Requests work in a browser but not in zhihu

The hot list and suggest commands use a different User-Agent (Zhihu Android
app) than your browser. For gated endpoints, make sure the cookie you copied
is from `www.zhihu.com` (not `m.zhihu.com`), and that you copied the **Value**
field of `z_c0`, not the Name.
