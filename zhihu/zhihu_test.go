package zhihu_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tamnd/zhihu-cli/zhihu"
)

const fakeHotListJSON = `{"data":[
  {"detail_text":"100 万热度","target":{"id":1234567890123456789,"title":"测试问题一","answer_count":50}},
  {"detail_text":"80 万热度","target":{"id":2049285900409091751,"title":"测试问题二","answer_count":30}},
  {"detail_text":"60 万热度","target":{"id":1111222233334444555,"title":"测试问题三","answer_count":10}}
],"paging":{"is_end":false}}`

const fakeSuggestJSON = `{"suggest":[
  {"query":"python自学攻略"},
  {"query":"python基础知识大全"},
  {"query":"python下载安装教程"}
]}`

func newTestClient(ts *httptest.Server) *zhihu.Client {
	cfg := zhihu.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	cfg.AppZA = "" // don't enforce x-app-za in most tests
	return zhihu.NewClient(cfg)
}

func TestHotSendsAndroidUA(t *testing.T) {
	var gotUA, gotZA string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		gotZA = r.Header.Get("x-app-za")
		_, _ = fmt.Fprint(w, fakeHotListJSON)
	}))
	defer ts.Close()

	// Use a config with AppZA set so we can verify the header is sent.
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
	if items[0].Answers <= 0 {
		t.Errorf("items[0].Answers = %d, want > 0", items[0].Answers)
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
	if items[0].Rank != 1 {
		t.Errorf("items[0].Rank = %d, want 1", items[0].Rank)
	}
	if items[0].Query == "" {
		t.Error("items[0].Query is empty")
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
