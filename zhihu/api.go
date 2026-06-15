package zhihu

import (
	"context"
	"fmt"
	neturl "net/url"
)

// Hot fetches the current Zhihu hot list. limit=0 returns all (up to 50).
func (c *Client) Hot(ctx context.Context, limit int) ([]HotItem, error) {
	n := 50
	if limit > 0 && limit < 50 {
		n = limit
	}
	var resp hotListResponse
	u := fmt.Sprintf("%s/api/v3/feed/topstory/hot-lists/total?limit=%d", c.cfg.BaseURL, n)
	if err := c.getJSON(ctx, u, &resp); err != nil {
		return nil, err
	}
	items := make([]HotItem, 0, len(resp.Data))
	for i, d := range resp.Data {
		id := fmt.Sprintf("%d", d.Target.ID)
		items = append(items, HotItem{
			Rank:      i + 1,
			Title:     d.Target.Title,
			Excerpt:   d.Target.Excerpt,
			Heat:      d.DetailText,
			Answers:   d.Target.AnswerCount,
			Followers: d.Target.FollowerCount,
			URL:       "https://www.zhihu.com/question/" + id,
		})
	}
	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}
	return items, nil
}

// Suggest fetches autocomplete suggestions for the given query.
func (c *Client) Suggest(ctx context.Context, query string, limit int) ([]Suggestion, error) {
	u := fmt.Sprintf("%s/api/v4/search/suggest?q=%s", c.cfg.BaseURL, neturl.QueryEscape(query))
	var resp suggestResponse
	if err := c.getJSON(ctx, u, &resp); err != nil {
		return nil, err
	}
	items := make([]Suggestion, 0, len(resp.Suggest))
	for i, s := range resp.Suggest {
		if s.Query == "" {
			continue
		}
		items = append(items, Suggestion{Rank: i + 1, Query: s.Query})
	}
	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}
	return items, nil
}

// Question fetches metadata and detail for a Zhihu question by id.
// Requires session cookie (ErrWalled if absent).
func (c *Client) Question(ctx context.Context, id string) (Question, error) {
	if c.cfg.Cookie == "" {
		return Question{}, ErrWalled
	}
	include := "data[*].is_normal,is_sticky,comment_count,view_count,follower_count,type,answer_count,detail,excerpt,description,topics"
	u := fmt.Sprintf("%s/api/v4/questions/%s?include=%s", c.cfg.BaseURL, id, neturl.QueryEscape(include))
	var w wireQuestion
	if err := c.getJSON(ctx, u, &w); err != nil {
		return Question{}, err
	}
	return questionFrom(w), nil
}

// Answers fetches answers for a question, up to limit (default 20), starting at offset.
// Requires session cookie.
func (c *Client) Answers(ctx context.Context, id string, limit, offset int) ([]Answer, error) {
	if c.cfg.Cookie == "" {
		return nil, ErrWalled
	}
	if limit <= 0 {
		limit = 20
	}
	include := "data[*].is_normal,admin_collapsed_by,reward_info,is_collapsed,content,excerpt,voteup_count,reshipment_settings,comment_count,created_time,updated_time,author"
	u := fmt.Sprintf("%s/api/v4/questions/%s/answers?limit=%d&offset=%d&sort_by=default&include=%s",
		c.cfg.BaseURL, id, limit, offset, neturl.QueryEscape(include))
	var resp wireAnswerList
	if err := c.getJSON(ctx, u, &resp); err != nil {
		return nil, err
	}
	out := make([]Answer, 0, len(resp.Data))
	for _, w := range resp.Data {
		out = append(out, answerFrom(w))
	}
	return out, nil
}

// Answer fetches one answer by its numeric id.
// Requires session cookie.
func (c *Client) Answer(ctx context.Context, id string) (Answer, error) {
	if c.cfg.Cookie == "" {
		return Answer{}, ErrWalled
	}
	include := "data[*].is_normal,admin_collapsed_by,content,excerpt,voteup_count,comment_count,created_time,updated_time,author"
	u := fmt.Sprintf("%s/api/v4/answers/%s?include=%s", c.cfg.BaseURL, id, neturl.QueryEscape(include))
	var w wireAnswer
	if err := c.getJSON(ctx, u, &w); err != nil {
		return Answer{}, err
	}
	return answerFromSingle(w, 0), nil
}

// Article fetches one Zhihu column article (文章) by its numeric id.
// Requires session cookie.
func (c *Client) Article(ctx context.Context, id string) (Article, error) {
	if c.cfg.Cookie == "" {
		return Article{}, ErrWalled
	}
	include := "data[*].is_normal,admin_closed_comment,reward_info,is_collapsed,content,excerpt,voteup_count,comment_count,author"
	u := fmt.Sprintf("%s/api/v4/articles/%s?include=%s", c.cfg.BaseURL, id, neturl.QueryEscape(include))
	var w wireArticle
	if err := c.getJSON(ctx, u, &w); err != nil {
		return Article{}, err
	}
	return articleFrom(w), nil
}

// User fetches a Zhihu user profile by url_token (slug) or numeric id.
// Requires session cookie.
func (c *Client) User(ctx context.Context, token string) (User, error) {
	if c.cfg.Cookie == "" {
		return User{}, ErrWalled
	}
	include := "locations,employments,gender,educations,business,voteup_count,thanked_Count,follower_count,following_count,answer_count,articles_count,question_count,avatar_url"
	u := fmt.Sprintf("%s/api/v4/members/%s?include=%s", c.cfg.BaseURL, neturl.PathEscape(token), neturl.QueryEscape(include))
	var w wireUser
	if err := c.getJSON(ctx, u, &w); err != nil {
		return User{}, err
	}
	return userFrom(w), nil
}

// Search searches Zhihu for query, returning up to limit results starting at offset.
// Requires session cookie.
func (c *Client) Search(ctx context.Context, query string, limit, offset int) ([]SearchResult, error) {
	if c.cfg.Cookie == "" {
		return nil, ErrWalled
	}
	if limit <= 0 {
		limit = 20
	}
	u := fmt.Sprintf("%s/api/v4/search_v3?t=general&q=%s&limit=%d&offset=%d",
		c.cfg.BaseURL, neturl.QueryEscape(query), limit, offset)
	var resp wireSearchResponse
	if err := c.getJSON(ctx, u, &resp); err != nil {
		return nil, err
	}
	out := make([]SearchResult, 0, len(resp.Data))
	rank := offset + 1
	for _, item := range resp.Data {
		if item.Type != "search_result" {
			continue
		}
		out = append(out, searchResultFrom(item, rank))
		rank++
	}
	return out, nil
}
