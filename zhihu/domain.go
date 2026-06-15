package zhihu

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

func init() { kit.Register(Domain{}) }

// Domain is the Zhihu driver for the any-cli/kit framework.
type Domain struct{}

// Info describes the scheme and hostnames a pasted link is matched against.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme:   "zhihu",
		Hosts:    []string{"zhihu.com", "www.zhihu.com", "zhuanlan.zhihu.com"},
		Identity: BaseIdentity(),
	}
}

// BaseIdentity is the help and version identity shared by the binary and any host.
func BaseIdentity() kit.Identity {
	return kit.Identity{
		Binary: "zhihu",
		Short:  "A command line for Zhihu (知乎).",
		Long: `zhihu reads Zhihu (知乎) data and prints clean, pipeable records.

It reads the hot list and search suggestions without any account. Question
detail, answers, articles, user profiles, and search results are available
with a session cookie (--cookie or ZHIHU_COOKIE).

Records come out as table, list, markdown, JSON, JSONL, CSV, TSV, url, or raw.

zhihu is an independent tool and is not affiliated with Zhihu or Zhihu Inc.`,
		Site: "https://www.zhihu.com",
		Repo: "https://github.com/tamnd/zhihu-cli",
	}
}

// Defaults seeds the framework baseline from the zhihu defaults.
func Defaults(c *kit.Config) {
	d := DefaultConfig()
	c.Rate = d.Rate
	c.Timeout = d.Timeout
	c.Retries = d.Retries
	c.UserAgent = d.UserAgent
}

// Register installs the client factory and every Zhihu operation onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)
	registerOps(app)
}

// Register is a convenience so callers don't need to name the zero-value Domain.
func Register(app *kit.App) { Domain{}.Register(app) }

// Session is the per-run client kit injects into every operation.
type Session struct {
	Client *Client
	Quiet  bool
}

// Progressf prints a one-line progress note to stderr unless quiet.
func (s *Session) Progressf(format string, args ...any) {
	if s == nil || s.Quiet {
		return
	}
	_, _ = fmt.Fprintf(os.Stderr, format+"\n", args...)
}

func newClient(_ context.Context, c kit.Config) (any, error) {
	cfg := DefaultConfig()
	if c.UserAgent != "" {
		cfg.UserAgent = c.UserAgent
	}
	if c.Rate > 0 {
		cfg.Rate = c.Rate
	}
	if c.Timeout > 0 {
		cfg.Timeout = c.Timeout
	}
	if c.Retries > 0 {
		cfg.Retries = c.Retries
	}
	if v, ok := c.Extra["cookie"]; ok && v != "" {
		cfg.Cookie = v
	}
	return &Session{Client: NewClient(cfg), Quiet: c.Quiet}, nil
}

// MapErr converts a library error into the kit error kind with the right exit code.
func MapErr(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, ErrWalled):
		return errs.NeedAuth("%s", err.Error())
	case errors.Is(err, ErrNotFound):
		return errs.NotFound("%s", err.Error())
	default:
		return err
	}
}

// Classify turns an input URL into the canonical (type, id).
func (Domain) Classify(input string) (uriType, id string, err error) {
	if input == "" {
		return "", "", errs.Usage("empty zhihu reference")
	}
	// Route by path segment — answer before question since /question/N/answer/M
	// contains both path segments.
	if anid, err2 := parseAnswerID(input); err2 == nil && strings.Contains(input, "/answer/") {
		return "answer", anid, nil
	}
	if strings.Contains(input, "/p/") {
		if aid, err2 := parseArticleID(input); err2 == nil {
			return "article", aid, nil
		}
	}
	if strings.Contains(input, "/question/") {
		if qid, err2 := parseQuestionID(input); err2 == nil {
			return "question", qid, nil
		}
	}
	return "", "", errs.Usage("unrecognised zhihu reference: %q", input)
}

// Locate returns the live https URL for a (type, id).
func (Domain) Locate(uriType, id string) (string, error) {
	switch uriType {
	case "question":
		return "https://www.zhihu.com/question/" + id, nil
	case "answer":
		return "https://www.zhihu.com/answer/" + id, nil
	case "article":
		return "https://zhuanlan.zhihu.com/p/" + id, nil
	case "user":
		return "https://www.zhihu.com/people/" + id, nil
	default:
		return "", errs.Usage("zhihu has no resource type %q", uriType)
	}
}
