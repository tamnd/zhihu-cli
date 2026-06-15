package zhihu_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tamnd/zhihu-cli/zhihu"
)

// --- fixtures ---

const fakeHotListJSON = `{"data":[
  {"detail_text":"951 万热度","target":{"id":1234567890123456789,"title":"测试问题一","answer_count":50}},
  {"detail_text":"800 万热度","target":{"id":2049285900409091751,"title":"测试问题二","answer_count":30}},
  {"detail_text":"600 万热度","target":{"id":1111222233334444555,"title":"测试问题三","answer_count":10}}
],"paging":{"is_end":false}}`

const fakeSuggestJSON = `{"suggest":[
  {"query":"python自学攻略"},
  {"query":"python基础知识大全"},
  {"query":"python下载安装教程"}
]}`

const fakeQuestionJSON = `{
  "id":12345,
  "title":"如何学习 Go 语言？",
  "detail":"<p>我是一个初学者，想学 Go 语言。</p>",
  "answer_count":100,
  "comment_count":20,
  "follower_count":500,
  "view_count":50000,
  "author":{"name":"张三","url_token":"zhangsan"},
  "created":1609459200,
  "updated_time":1620000000,
  "is_closed":false
}`

const fakeAnswerListJSON = `{"data":[
  {"id":111,"author":{"name":"李四","url_token":"lisi"},"content":"<p>推荐官方文档。</p>","excerpt":"推荐官方文档。","voteup_count":500,"comment_count":10,"created_time":1609500000,"updated_time":1620100000,"question":{"id":12345,"title":"如何学习 Go 语言？"}},
  {"id":222,"author":{"name":"王五","url_token":"wangwu"},"content":"<p>多写项目。</p>","excerpt":"多写项目。","voteup_count":300,"comment_count":5,"created_time":1609600000,"updated_time":1620200000,"question":{"id":12345,"title":"如何学习 Go 语言？"}}
],"paging":{"is_end":false,"totals":100}}`

const fakeAnswerJSON = `{
  "id":111,
  "author":{"name":"李四","url_token":"lisi"},
  "content":"<p>推荐官方文档，同时多写项目。</p>",
  "excerpt":"推荐官方文档。",
  "voteup_count":500,
  "comment_count":10,
  "created_time":1609500000,
  "updated_time":1620100000,
  "question":{"id":12345,"title":"如何学习 Go 语言？"}
}`

const fakeArticleJSON = `{
  "id":999,
  "title":"Go 语言入门指南",
  "content":"<p>Go 是一门现代化语言。</p>",
  "excerpt":"Go 是一门现代化语言。",
  "voteup_count":200,
  "comment_count":15,
  "author":{"name":"赵六","url_token":"zhaoliu"},
  "created":1609459200,
  "updated":1620000000
}`

const fakeUserJSON = `{
  "url_token":"zhangsan",
  "name":"张三",
  "headline":"Go 语言爱好者",
  "description":"热爱编程",
  "gender":1,
  "follower_count":10000,
  "following_count":100,
  "answer_count":50,
  "articles_count":10,
  "question_count":20,
  "voteup_count":50000
}`

const fakeSearchJSON = `{"data":[
  {"type":"search_result","object":{"type":"question","id":12345,"title":"如何学习 Go？","excerpt":"问题简介"}},
  {"type":"search_result","object":{"type":"article","id":999,"title":"Go 入门指南","excerpt":"文章简介"}}
],"paging":{"is_end":false}}`

// --- helpers ---

func newTestClient(ts *httptest.Server) *zhihu.Client {
	cfg := zhihu.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	cfg.AppZA = ""
	return zhihu.NewClient(cfg)
}

func newTestClientWithCookie(ts *httptest.Server, cookie string) *zhihu.Client {
	cfg := zhihu.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	cfg.AppZA = ""
	cfg.Cookie = cookie
	return zhihu.NewClient(cfg)
}

// --- hot ---

func TestHotSendsAndroidUA(t *testing.T) {
	var gotUA, gotZA string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		gotZA = r.Header.Get("x-app-za")
		_, _ = fmt.Fprint(w, fakeHotListJSON)
	}))
	defer ts.Close()

	cfg := zhihu.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	c := zhihu.NewClient(cfg)

	_, err := c.Hot(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}
	if gotUA == "" {
		t.Error("User-Agent not sent")
	}
	if gotZA == "" {
		t.Error("x-app-za not sent")
	}
}

func TestHotParsesItems(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeHotListJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	items, err := c.Hot(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 {
		t.Fatalf("len(items) = %d, want 3", len(items))
	}
	if items[0].Rank != 1 {
		t.Errorf("items[0].Rank = %d, want 1", items[0].Rank)
	}
	if items[0].Title != "测试问题一" {
		t.Errorf("items[0].Title = %q, want 测试问题一", items[0].Title)
	}
	if items[0].Heat == "" {
		t.Error("items[0].Heat is empty")
	}
	const wantPrefix = "https://www.zhihu.com/question/"
	if len(items[0].URL) < len(wantPrefix) || items[0].URL[:len(wantPrefix)] != wantPrefix {
		t.Errorf("items[0].URL = %q, want prefix %q", items[0].URL, wantPrefix)
	}
}

func TestHotLimitRespected(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeHotListJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	items, err := c.Hot(context.Background(), 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Errorf("len(items) = %d, want 2", len(items))
	}
}

func TestHotRetriesOn503(t *testing.T) {
	var hits int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = fmt.Fprint(w, fakeHotListJSON)
	}))
	defer ts.Close()

	cfg := zhihu.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	cfg.AppZA = ""
	cfg.Retries = 3
	c := zhihu.NewClient(cfg)

	_, err := c.Hot(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
}

// --- suggest ---

func TestSuggestParsesItems(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeSuggestJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	items, err := c.Suggest(context.Background(), "python", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 {
		t.Fatalf("len(items) = %d, want 3", len(items))
	}
	if items[0].Rank != 1 || items[0].Query == "" {
		t.Errorf("items[0] = %+v, want Rank=1 and non-empty Query", items[0])
	}
}

func TestSuggestLimitRespected(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeSuggestJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	items, err := c.Suggest(context.Background(), "python", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Errorf("len(items) = %d, want 2", len(items))
	}
}

// --- question ---

func TestQuestionWalledWithoutCookie(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeQuestionJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, err := c.Question(context.Background(), "12345")
	if err == nil {
		t.Fatal("expected ErrWalled, got nil")
	}
}

func TestQuestionParsesFields(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeQuestionJSON)
	}))
	defer ts.Close()

	c := newTestClientWithCookie(ts, "testtoken")
	q, err := c.Question(context.Background(), "12345")
	if err != nil {
		t.Fatal(err)
	}
	if q.ID != 12345 {
		t.Errorf("ID = %d, want 12345", q.ID)
	}
	if q.Title != "如何学习 Go 语言？" {
		t.Errorf("Title = %q", q.Title)
	}
	if q.Answers != 100 {
		t.Errorf("Answers = %d, want 100", q.Answers)
	}
	if q.Author != "张三" {
		t.Errorf("Author = %q, want 张三", q.Author)
	}
	if q.CreatedAt == "" {
		t.Error("CreatedAt is empty")
	}
	if q.URL == "" {
		t.Error("URL is empty")
	}
}

func TestQuestionHTMLStripped(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeQuestionJSON)
	}))
	defer ts.Close()

	c := newTestClientWithCookie(ts, "testtoken")
	q, err := c.Question(context.Background(), "12345")
	if err != nil {
		t.Fatal(err)
	}
	for _, ch := range q.Detail {
		if ch == '<' || ch == '>' {
			t.Errorf("Detail still contains HTML tags: %q", q.Detail)
			break
		}
	}
}

// --- answers ---

func TestAnswersWalledWithoutCookie(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeAnswerListJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, err := c.Answers(context.Background(), "12345", 0, 0)
	if err == nil {
		t.Fatal("expected ErrWalled, got nil")
	}
}

func TestAnswersParsesItems(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeAnswerListJSON)
	}))
	defer ts.Close()

	c := newTestClientWithCookie(ts, "testtoken")
	items, err := c.Answers(context.Background(), "12345", 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("len(items) = %d, want 2", len(items))
	}
	if items[0].Author != "李四" {
		t.Errorf("items[0].Author = %q, want 李四", items[0].Author)
	}
	if items[0].Votes != 500 {
		t.Errorf("items[0].Votes = %d, want 500", items[0].Votes)
	}
	if items[0].URL == "" {
		t.Error("items[0].URL is empty")
	}
}

// --- answer ---

func TestAnswerWalledWithoutCookie(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeAnswerJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, err := c.Answer(context.Background(), "111")
	if err == nil {
		t.Fatal("expected ErrWalled, got nil")
	}
}

func TestAnswerParsesFields(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeAnswerJSON)
	}))
	defer ts.Close()

	c := newTestClientWithCookie(ts, "testtoken")
	a, err := c.Answer(context.Background(), "111")
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != 111 {
		t.Errorf("ID = %d, want 111", a.ID)
	}
	if a.Author != "李四" {
		t.Errorf("Author = %q, want 李四", a.Author)
	}
	if a.Votes != 500 {
		t.Errorf("Votes = %d, want 500", a.Votes)
	}
}

// --- article ---

func TestArticleWalledWithoutCookie(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeArticleJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, err := c.Article(context.Background(), "999")
	if err == nil {
		t.Fatal("expected ErrWalled, got nil")
	}
}

func TestArticleParsesFields(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeArticleJSON)
	}))
	defer ts.Close()

	c := newTestClientWithCookie(ts, "testtoken")
	a, err := c.Article(context.Background(), "999")
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != 999 {
		t.Errorf("ID = %d, want 999", a.ID)
	}
	if a.Title != "Go 语言入门指南" {
		t.Errorf("Title = %q", a.Title)
	}
	if a.Author != "赵六" {
		t.Errorf("Author = %q", a.Author)
	}
	if a.URL == "" || a.URL[:len("https://zhuanlan")] != "https://zhuanlan" {
		t.Errorf("URL = %q, want zhuanlan prefix", a.URL)
	}
}

// --- user ---

func TestUserWalledWithoutCookie(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeUserJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, err := c.User(context.Background(), "zhangsan")
	if err == nil {
		t.Fatal("expected ErrWalled, got nil")
	}
}

func TestUserParsesFields(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeUserJSON)
	}))
	defer ts.Close()

	c := newTestClientWithCookie(ts, "testtoken")
	u, err := c.User(context.Background(), "zhangsan")
	if err != nil {
		t.Fatal(err)
	}
	if u.Name != "张三" {
		t.Errorf("Name = %q, want 张三", u.Name)
	}
	if u.URLToken != "zhangsan" {
		t.Errorf("URLToken = %q, want zhangsan", u.URLToken)
	}
	if u.Followers != 10000 {
		t.Errorf("Followers = %d, want 10000", u.Followers)
	}
	if u.Gender != "male" {
		t.Errorf("Gender = %q, want male", u.Gender)
	}
	if u.URL == "" {
		t.Error("URL is empty")
	}
}

// --- search ---

func TestSearchWalledWithoutCookie(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeSearchJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, err := c.Search(context.Background(), "go语言", 10, 0)
	if err == nil {
		t.Fatal("expected ErrWalled, got nil")
	}
}

func TestSearchParsesResults(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeSearchJSON)
	}))
	defer ts.Close()

	c := newTestClientWithCookie(ts, "testtoken")
	items, err := c.Search(context.Background(), "go语言", 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("len(items) = %d, want 2", len(items))
	}
	if items[0].Type != "question" {
		t.Errorf("items[0].Type = %q, want question", items[0].Type)
	}
	if items[1].Type != "article" {
		t.Errorf("items[1].Type = %q, want article", items[1].Type)
	}
}

// --- cookie threading ---

func TestCookieSetInHeaders(t *testing.T) {
	var gotCookie, gotAuth string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotCookie = r.Header.Get("Cookie")
		gotAuth = r.Header.Get("Authorization")
		_, _ = fmt.Fprint(w, fakeQuestionJSON)
	}))
	defer ts.Close()

	c := newTestClientWithCookie(ts, "mytesttoken")
	_, _ = c.Question(context.Background(), "12345")

	if gotCookie == "" {
		t.Error("Cookie header not sent")
	}
	if gotAuth == "" {
		t.Error("Authorization header not sent")
	}
}

func TestCookieWithZC0Prefix(t *testing.T) {
	var gotCookie string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotCookie = r.Header.Get("Cookie")
		_, _ = fmt.Fprint(w, fakeQuestionJSON)
	}))
	defer ts.Close()

	c := newTestClientWithCookie(ts, "z_c0=mytesttoken")
	_, _ = c.Question(context.Background(), "12345")

	if gotCookie != "z_c0=mytesttoken" {
		t.Errorf("Cookie header = %q, want %q", gotCookie, "z_c0=mytesttoken")
	}
}

// --- 401 mapped to ErrWalled ---

func TestHTTP401MapsToErrWalled(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer ts.Close()

	c := newTestClientWithCookie(ts, "badtoken")
	_, err := c.Question(context.Background(), "12345")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
