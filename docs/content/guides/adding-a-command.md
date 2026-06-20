---
title: "Extend zhihu-cli"
description: "Add a new Zhihu surface as a command, HTTP route, and URI-addressable resource."
weight: 10
---

`zhihu-cli` exposes eight commands today. The same pattern works if you want
to add a new surface — a video (`zvideo`), a column (`zhuanlan`), or a pin
(`想法`). The change touches three places: a type, a client method, and an
operation registration. Everything else — the CLI, the HTTP server, MCP, and
the resource-URI driver — updates itself.

## 1. Add the type

In `zhihu/types.go`, add a struct and the wire type it decodes from:

```go
// Zvideo is a Zhihu video post.
type Zvideo struct {
    ID          int64  `json:"id"`
    Title       string `json:"title"`
    Description string `json:"description" table:",truncate"`
    Author      string `json:"author"`
    AuthorToken string `json:"author_token"`
    Plays       int    `json:"plays"       table:",right"`
    URL         string `json:"url"         kit:"url" table:",truncate"`
}

// wire type, unexported
type wireZvideo struct {
    ID          int64      `json:"id"`
    Title       string     `json:"title"`
    Description string     `json:"description"`
    PlayCount   int        `json:"play_count"`
    Author      wireAuthor `json:"author"`
}
```

Add a converter in `zhihu/wire.go`:

```go
func zvideoFrom(w wireZvideo) Zvideo {
    return Zvideo{
        ID:          w.ID,
        Title:       w.Title,
        Description: stripHTML(w.Description),
        Author:      w.Author.Name,
        AuthorToken: w.Author.URLToken,
        Plays:       w.PlayCount,
        URL:         fmt.Sprintf("https://www.zhihu.com/zvideo/%d", w.ID),
    }
}
```

## 2. Add the client method

In `zhihu/api.go`, add a method on `*Client`. Gated surfaces require the cookie
guard; open surfaces (like hot and suggest) do not.

```go
// Zvideo fetches a Zhihu video post by numeric id.
// Requires session cookie.
func (c *Client) Zvideo(ctx context.Context, id string) (Zvideo, error) {
    if c.cfg.Cookie == "" {
        return Zvideo{}, ErrWalled
    }
    include := "data[*].author,play_count,description"
    u := fmt.Sprintf("%s/api/v4/zvideos/%s?include=%s",
        c.cfg.BaseURL, id, neturl.QueryEscape(include))
    var w wireZvideo
    if err := c.getJSON(ctx, u, &w); err != nil {
        return Zvideo{}, err
    }
    return zvideoFrom(w), nil
}
```

## 3. Register the operation

In `zhihu/ops.go`, add an input struct, a handler, and register both:

```go
type zvideoIn struct {
    ID   string   `kit:"arg" help:"zvideo id or URL"`
    Sess *Session `kit:"inject"`
}

func registerZvideo(app *kit.App) {
    kit.Handle(app, kit.OpMeta{
        Name:    "zvideo",
        Group:   "read",
        Single:  true,
        Summary: "One Zhihu video post (requires --cookie)",
        Args:    []kit.Arg{{Name: "id-or-url", Help: "zvideo id or URL"}},
    }, func(ctx context.Context, in zvideoIn, emit func(Zvideo) error) error {
        id, err := parseZvideoID(in.ID)
        if err != nil {
            return errs.Usage("%s", err.Error())
        }
        in.Sess.Progressf("fetching zvideo %s", id)
        v, err := in.Sess.Client.Zvideo(ctx, id)
        if err != nil {
            return MapErr(err)
        }
        return emit(v)
    })
}
```

Then call `registerZvideo(app)` from `registerOps`.

That is the whole change:

```bash
zhihu zvideo 1234567            # from the CLI
curl 'localhost:7777/v1/zvideo/1234567'  # from the HTTP server
ant get zhihu://zvideo/1234567  # as a resource URI via ant
```

## Error mapping

`MapErr` in `zhihu/domain.go` translates sentinel errors to exit codes:

| Error | Exit | Meaning |
|-------|------|---------|
| `ErrWalled` | 4 | cookie required |
| `ErrNotFound` | 5 | 404 from Zhihu |

Return the result of `MapErr(err)` from every handler; do not handle `ErrWalled`
or `ErrNotFound` directly in the handler.

See [resource URIs](/guides/resource-uris/) for how a host like `ant` addresses
the new type once it is registered.
