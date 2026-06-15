---
title: "Output formats"
description: "The output contract every command shares: formats, fields, and templates."
weight: 30
---

Every command in `zhihu` renders through one formatter. Pick a format with
`-o`, or let `zhihu` choose: a table when writing to a terminal, JSONL when
piped.

## Formats

```bash
zhihu hot -o table     # aligned columns for reading (default in terminal)
zhihu hot -o list      # key: value pairs, one per line
zhihu hot -o markdown  # markdown table
zhihu hot -o jsonl     # one JSON object per line (best for pipes)
zhihu hot -o json      # a single JSON array
zhihu hot -o csv       # comma-separated
zhihu hot -o tsv       # tab-separated
zhihu hot -o url       # just the URL field, one per line
zhihu hot -o raw       # the unformatted bytes from the API
```

| Format | Best for |
|--------|---------|
| `table` | Reading on a terminal |
| `list` | Long values, one field per line |
| `markdown` | Pasting into docs or GitHub comments |
| `jsonl` | Piping into `jq` or another tool, one object at a time |
| `json` | Loading a whole result as an array |
| `csv` / `tsv` | Spreadsheets and column math |
| `url` | Feeding URLs into other commands |
| `raw` | Debugging — the raw API response |

## Narrowing columns

```bash
zhihu hot --fields rank,title,heat
zhihu answers 20010423 --fields author,votes,content
```

`--no-header` drops the header row in `table` and `csv` output.

## Templating rows

For full control over each line, apply a Go `text/template`. Fields are the
JSON keys, capitalised:

```bash
zhihu hot --template '{{.Rank}}. {{.Title}} ({{.Heat}})'
zhihu answers 20010423 --template '{{.Author}}: {{.Votes}} votes'
zhihu user zhangsan --template '{{.Name}} — {{.Headline}}'
```

## Auto-detection

The default adapts to the destination:

```bash
zhihu hot            # table (terminal)
zhihu hot | wc -l   # JSONL (pipe)
```

You only reach for `-o` when you want something other than that default.

## Example: zhihu hot table output

```
RANK  TITLE                          HEAT          ANSWERS  URL
1     如何评价2024年中国GDP数据？      951 万热度    342      https://www.zhihu.com/question/...
2     怎么看待这件事？                 800 万热度    211      https://www.zhihu.com/question/...
```

## Example: zhihu hot JSONL

```json
{"rank":1,"title":"如何评价2024年中国GDP数据？","heat":"951 万热度","answers":342,"url":"https://www.zhihu.com/question/..."}
{"rank":2,"title":"怎么看待这件事？","heat":"800 万热度","answers":211,"url":"https://www.zhihu.com/question/..."}
```
