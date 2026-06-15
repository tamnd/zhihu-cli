package zhihu

import (
	"context"
	"net/url"
	"strings"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

func registerOps(app *kit.App) {
	registerHot(app)
	registerSuggest(app)
	registerQuestion(app)
	registerAnswers(app)
	registerAnswer(app)
	registerArticle(app)
	registerUser(app)
	registerSearch(app)
}

func effectiveLimit(n, def int) int {
	if n > 0 {
		return n
	}
	return def
}

// --- hot ---

type hotIn struct {
	Limit int      `kit:"flag,inherit" help:"max records"`
	Sess  *Session `kit:"inject"`
}

func registerHot(app *kit.App) {
	kit.Handle(app, kit.OpMeta{
		Name:    "hot",
		Group:   "read",
		List:    true,
		Summary: "Zhihu hot list (知乎热榜)",
	}, func(ctx context.Context, in hotIn, emit func(HotItem) error) error {
		limit := effectiveLimit(in.Limit, 20)
		in.Sess.Progressf("fetching hot list")
		items, err := in.Sess.Client.Hot(ctx, limit)
		if err != nil {
			return MapErr(err)
		}
		return emitAll(items, emit)
	})
}

// --- suggest ---

type suggestIn struct {
	Query []string `kit:"arg,variadic" help:"search terms"`
	Limit int      `kit:"flag,inherit" help:"max records"`
	Sess  *Session `kit:"inject"`
}

func registerSuggest(app *kit.App) {
	kit.Handle(app, kit.OpMeta{
		Name:    "suggest",
		Group:   "read",
		List:    true,
		Summary: "Search autocomplete suggestions",
		Args:    []kit.Arg{{Name: "query", Help: "search terms", Variadic: true}},
	}, func(ctx context.Context, in suggestIn, emit func(Suggestion) error) error {
		if len(in.Query) == 0 {
			return errs.Usage("suggest requires a query")
		}
		q := url.QueryEscape(strings.Join(in.Query, " "))
		limit := effectiveLimit(in.Limit, 10)
		in.Sess.Progressf("fetching suggestions for %q", strings.Join(in.Query, " "))
		items, err := in.Sess.Client.Suggest(ctx, q, limit)
		if err != nil {
			return MapErr(err)
		}
		return emitAll(items, emit)
	})
}

// --- question ---

type questionIn struct {
	ID   string   `kit:"arg" help:"question id or URL"`
	Sess *Session `kit:"inject"`
}

func registerQuestion(app *kit.App) {
	kit.Handle(app, kit.OpMeta{
		Name:    "question",
		Group:   "read",
		Single:  true,
		Summary: "Zhihu question detail (requires --cookie)",
		Args:    []kit.Arg{{Name: "id-or-url", Help: "question id or URL"}},
	}, func(ctx context.Context, in questionIn, emit func(Question) error) error {
		id, err := parseQuestionID(in.ID)
		if err != nil {
			return errs.Usage("%s", err.Error())
		}
		in.Sess.Progressf("fetching question %s", id)
		q, err := in.Sess.Client.Question(ctx, id)
		if err != nil {
			return MapErr(err)
		}
		return emit(q)
	})
}

// --- answers ---

type answersIn struct {
	ID     string   `kit:"arg" help:"question id or URL"`
	Limit  int      `kit:"flag,inherit" help:"max records"`
	Offset int      `kit:"flag" help:"skip this many answers"`
	Sess   *Session `kit:"inject"`
}

func registerAnswers(app *kit.App) {
	kit.Handle(app, kit.OpMeta{
		Name:    "answers",
		Group:   "read",
		List:    true,
		Summary: "Answers to a Zhihu question (requires --cookie)",
		Args:    []kit.Arg{{Name: "id-or-url", Help: "question id or URL"}},
	}, func(ctx context.Context, in answersIn, emit func(Answer) error) error {
		id, err := parseQuestionID(in.ID)
		if err != nil {
			return errs.Usage("%s", err.Error())
		}
		limit := effectiveLimit(in.Limit, 20)
		in.Sess.Progressf("fetching answers for question %s", id)
		items, err := in.Sess.Client.Answers(ctx, id, limit, in.Offset)
		if err != nil {
			return MapErr(err)
		}
		return emitAll(items, emit)
	})
}

// --- answer ---

type answerIn struct {
	ID   string   `kit:"arg" help:"answer id or URL"`
	Sess *Session `kit:"inject"`
}

func registerAnswer(app *kit.App) {
	kit.Handle(app, kit.OpMeta{
		Name:    "answer",
		Group:   "read",
		Single:  true,
		Summary: "One Zhihu answer (requires --cookie)",
		Args:    []kit.Arg{{Name: "id-or-url", Help: "answer id or URL"}},
	}, func(ctx context.Context, in answerIn, emit func(Answer) error) error {
		id, err := parseAnswerID(in.ID)
		if err != nil {
			return errs.Usage("%s", err.Error())
		}
		in.Sess.Progressf("fetching answer %s", id)
		a, err := in.Sess.Client.Answer(ctx, id)
		if err != nil {
			return MapErr(err)
		}
		return emit(a)
	})
}

// --- article ---

type articleIn struct {
	ID   string   `kit:"arg" help:"article id or URL"`
	Sess *Session `kit:"inject"`
}

func registerArticle(app *kit.App) {
	kit.Handle(app, kit.OpMeta{
		Name:    "article",
		Group:   "read",
		Single:  true,
		Summary: "One Zhihu column article (requires --cookie)",
		Args:    []kit.Arg{{Name: "id-or-url", Help: "article id or URL"}},
	}, func(ctx context.Context, in articleIn, emit func(Article) error) error {
		id, err := parseArticleID(in.ID)
		if err != nil {
			return errs.Usage("%s", err.Error())
		}
		in.Sess.Progressf("fetching article %s", id)
		a, err := in.Sess.Client.Article(ctx, id)
		if err != nil {
			return MapErr(err)
		}
		return emit(a)
	})
}

// --- user ---

type userIn struct {
	Token string   `kit:"arg" help:"url_token, @handle, or profile URL"`
	Sess  *Session `kit:"inject"`
}

func registerUser(app *kit.App) {
	kit.Handle(app, kit.OpMeta{
		Name:    "user",
		Group:   "read",
		Single:  true,
		Summary: "Zhihu user profile (requires --cookie)",
		Args:    []kit.Arg{{Name: "token-or-url", Help: "url_token, @handle, or profile URL"}},
	}, func(ctx context.Context, in userIn, emit func(User) error) error {
		tok, err := parseUserToken(in.Token)
		if err != nil {
			return errs.Usage("%s", err.Error())
		}
		in.Sess.Progressf("fetching profile for %s", tok)
		u, err := in.Sess.Client.User(ctx, tok)
		if err != nil {
			return MapErr(err)
		}
		return emit(u)
	})
}

// --- search ---

type searchIn struct {
	Query  []string `kit:"arg,variadic" help:"search terms"`
	Limit  int      `kit:"flag,inherit" help:"max records"`
	Offset int      `kit:"flag" help:"skip this many results"`
	Sess   *Session `kit:"inject"`
}

func registerSearch(app *kit.App) {
	kit.Handle(app, kit.OpMeta{
		Name:    "search",
		Group:   "read",
		List:    true,
		Summary: "Search Zhihu (requires --cookie)",
		Args:    []kit.Arg{{Name: "query", Help: "search terms", Variadic: true}},
	}, func(ctx context.Context, in searchIn, emit func(SearchResult) error) error {
		if len(in.Query) == 0 {
			return errs.Usage("search requires a query")
		}
		q := strings.Join(in.Query, " ")
		limit := effectiveLimit(in.Limit, 20)
		in.Sess.Progressf("searching for %q", q)
		items, err := in.Sess.Client.Search(ctx, q, limit, in.Offset)
		if err != nil {
			return MapErr(err)
		}
		return emitAll(items, emit)
	})
}

func emitAll[T any](items []T, emit func(T) error) error {
	for _, it := range items {
		if err := emit(it); err != nil {
			return err
		}
	}
	return nil
}
