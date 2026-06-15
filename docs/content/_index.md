---
title: "zhihu"
description: "A command line for Zhihu (知乎)."
heroTitle: "Zhihu, from the command line"
heroLead: "Read the hot list, questions, answers, articles, and user profiles. One pure-Go binary, no API key, output that pipes into the rest of your tools."
heroPrimaryURL: "/getting-started/quick-start/"
heroPrimaryText: "Get started"
---

`zhihu` reads [Zhihu](https://www.zhihu.com) (知乎) over plain HTTPS, shapes
responses into clean records, and prints output that pipes into the rest of
your tools.

```bash
zhihu hot                              # hot list (no login needed)
zhihu suggest 人工智能                 # autocomplete suggestions
zhihu question 20010423               # question detail (cookie needed)
zhihu answers 20010423 -n 10          # top 10 answers
zhihu user zhangsan -o json           # user profile as JSON
zhihu search 量子计算 -o jsonl        # search results as JSONL
```

There is nothing to sign up for. The hot list and autocomplete work without any
account. For questions, answers, articles, users, and search, you need your
Zhihu session cookie (`z_c0`).

## Two ways to use it

- **As a command** for reading Zhihu by hand or in a script. Start with the
  [quick start](/getting-started/quick-start/).
- **As a resource-URI driver** so a host like
  [ant](https://github.com/tamnd/ant) can address Zhihu as `zhihu://` URIs.
  See [resource URIs](/guides/resource-uris/).

## Where to go next

- New here? Read the [introduction](/getting-started/introduction/), then the
  [quick start](/getting-started/quick-start/).
- Installing? See [installation](/getting-started/installation/).
- Need the full flag reference? See [CLI reference](/reference/cli/).
- Something not working? See [troubleshooting](/reference/troubleshooting/).
