package zhihu

import (
	"context"
	"time"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

// domain.go exposes zhihu as a kit Domain driver.
//
// A multi-domain host (ant) enables it with a single blank import:
//
//	import _ "github.com/tamnd/zhihu-cli/zhihu"
//
// The same Domain also builds the standalone zhihu binary (see cli.NewApp).
func init() { kit.Register(Domain{}) }

// Domain is the zhihu driver.
type Domain struct{}

// Info describes the scheme, the hostnames a pasted link is matched against,
// and the identity reused for the binary's help and version.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "zhihu",
		Hosts:  []string{Host},
		Identity: kit.Identity{
			Binary: "zhihu",
			Short:  "Zhihu hot list and search suggestions (知乎)",
			Long: `zhihu fetches the current Zhihu hot-list and search suggestions
from the public Zhihu mobile API. No login required.`,
			Site: Host,
			Repo: "https://github.com/tamnd/zhihu-cli",
		},
	}
}

// Register installs the client factory and every operation onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	// hot: list the current Zhihu hot questions (热榜)
	kit.Handle(app, kit.OpMeta{
		Name:    "hot",
		Group:   "read",
		List:    true,
		Summary: "List the current Zhihu hot questions (热榜)",
	}, hotOp)

	// suggest: autocomplete suggestions for a query
	kit.Handle(app, kit.OpMeta{
		Name:    "suggest",
		Group:   "read",
		List:    true,
		Summary: "Get autocomplete suggestions for a search query",
		Args:    []kit.Arg{{Name: "query", Help: "search query to autocomplete"}},
	}, suggestOp)
}

// newClient builds the client from host-resolved config.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
	c := DefaultConfig()
	if cfg.UserAgent != "" {
		c.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		c.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		c.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		c.Timeout = cfg.Timeout
	}
	return NewClient(c), nil
}

// --- inputs ---

type hotInput struct {
	Limit  int           `kit:"flag,inherit" help:"max results"`
	Delay  time.Duration `kit:"flag,inherit" help:"minimum spacing between requests"`
	Client *Client       `kit:"inject"`
}

type suggestInput struct {
	Query  string        `kit:"arg" help:"search query to autocomplete"`
	Limit  int           `kit:"flag,inherit" help:"max results"`
	Delay  time.Duration `kit:"flag,inherit" help:"minimum spacing between requests"`
	Client *Client       `kit:"inject"`
}

// --- handlers ---

func hotOp(ctx context.Context, in hotInput, emit func(HotItem) error) error {
	limit := in.Limit
	if limit <= 0 {
		limit = 20
	}
	items, err := in.Client.Hot(ctx, limit)
	if err != nil {
		return mapErr(err)
	}
	for _, item := range items {
		if err := emit(item); err != nil {
			return err
		}
	}
	return nil
}

func suggestOp(ctx context.Context, in suggestInput, emit func(Suggestion) error) error {
	limit := in.Limit
	if limit <= 0 {
		limit = 10
	}
	items, err := in.Client.Suggest(ctx, in.Query, limit)
	if err != nil {
		return mapErr(err)
	}
	for _, item := range items {
		if err := emit(item); err != nil {
			return err
		}
	}
	return nil
}

// --- Resolver: pure string functions, no network ---

// Classify turns an input into the canonical (type, id).
// Zhihu questions live at /question/{id}.
func (Domain) Classify(input string) (uriType, id string, err error) {
	if input == "" {
		return "", "", errs.Usage("empty zhihu reference")
	}
	return "hot", input, nil
}

// Locate returns the live https URL for a (type, id).
func (Domain) Locate(uriType, id string) (string, error) {
	switch uriType {
	case "hot":
		return "https://www.zhihu.com/question/" + id, nil
	default:
		return "", errs.Usage("zhihu has no resource type %q", uriType)
	}
}

// mapErr converts a library error into the kit error kind.
func mapErr(err error) error {
	return err
}
