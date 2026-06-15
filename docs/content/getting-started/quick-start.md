---
title: "Quick start"
description: "Fetch your first record with zhihu."
weight: 30
---

Once `zhihu` is on your `PATH`, the hot list is the easiest place to start:

```bash
zhihu hot
```

You get an aligned table. Ask for JSON when you want to pipe it:

```bash
$ zhihu hot -o json | jq '.[0]'
{
  "rank": 1,
  "title": "如何评价2024年中国GDP数据？",
  "heat": "951 万热度",
  "answers": 342,
  "url": "https://www.zhihu.com/question/123456789"
}
```

## Shape the output

The same flags work on every command:

```bash
zhihu hot --fields rank,title,heat    # keep only these columns
zhihu hot --template '{{.Rank}}. {{.Title}}'  # custom line format
zhihu hot -o jsonl | jq .url          # one object per line, into jq
zhihu hot -n 5                        # top 5 only
```

`-o` takes `table`, `list`, `markdown`, `json`, `jsonl`, `csv`, `tsv`, `url`,
or `raw`. See [output formats](/reference/output/) for the full reference.

## Autocomplete suggestions

```bash
zhihu suggest 人工智能
zhihu suggest 如何学习 编程 -n 5
```

## Set up your cookie

The next commands require a Zhihu session cookie. Get it from DevTools:

1. Open https://www.zhihu.com in Chrome and log in.
2. Press F12 → Application → Cookies → `www.zhihu.com`.
3. Find the cookie named `z_c0` and copy its value.
4. Export it:

```bash
export ZHIHU_COOKIE="paste_your_z_c0_value_here"
```

Or pass it per command:

```bash
zhihu question 20010423 --cookie "paste_your_z_c0_value_here"
```

## Read a question

```bash
# By numeric id
zhihu question 20010423

# By URL
zhihu question https://www.zhihu.com/question/20010423

# As JSON
zhihu question 20010423 -o json | jq .
```

## Read answers

```bash
# Top 20 answers (default)
zhihu answers 20010423

# Top 5 as JSONL
zhihu answers 20010423 -n 5 -o jsonl

# One specific answer
zhihu answer 1234567
```

## Read an article

```bash
# By article id
zhihu article 111222

# By URL (both forms work)
zhihu article https://zhuanlan.zhihu.com/p/111222
zhihu article https://www.zhihu.com/p/111222
```

## Look up a user

```bash
zhihu user zhangsan
zhihu user @zhangsan
zhihu user https://www.zhihu.com/people/zhangsan
```

## Search

```bash
zhihu search 量子计算
zhihu search 如何 学习 Go 语言 -n 10 -o jsonl
```

## Serve it

The same operations are available over HTTP and to agents over MCP:

```bash
zhihu serve --addr :7777 &
curl -s 'localhost:7777/v1/hot'          # NDJSON, one record per line
zhihu mcp                                 # MCP over stdio
```
