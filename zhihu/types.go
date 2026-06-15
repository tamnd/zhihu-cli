package zhihu

// HotItem is one entry from the Zhihu hot list (热榜).
type HotItem struct {
	Rank      int    `json:"rank"`
	Title     string `json:"title"`
	Excerpt   string `json:"excerpt"   table:",truncate"`
	Heat      string `json:"heat"`      // e.g. "951 万热度"
	Answers   int    `json:"answers"   table:",right"` // answer_count
	Followers int    `json:"followers" table:",right"` // follower_count
	URL       string `json:"url"       kit:"url" table:",truncate"`
}

// Suggestion is one autocomplete result from the Zhihu search suggestion API.
type Suggestion struct {
	Rank  int    `json:"rank"`
	Query string `json:"query"` // suggested search string
}

// Question is metadata for a Zhihu question (问题).
// Requires session cookie for full detail.
type Question struct {
	ID          int64    `json:"id"`
	Title       string   `json:"title"`
	Excerpt     string   `json:"excerpt"      table:",truncate"`
	Detail      string   `json:"detail"       table:",truncate"`
	Answers     int      `json:"answers"      table:",right"`
	Comments    int      `json:"comments"     table:",right"`
	Followers   int      `json:"followers"    table:",right"`
	Views       int64    `json:"views"        table:",right"`
	Author      string   `json:"author"`
	AuthorToken string   `json:"author_token"`
	Topics      []string `json:"topics"`
	CreatedAt   string   `json:"created_at"`
	UpdatedAt   string   `json:"updated_at"`
	IsClosed    bool     `json:"is_closed"`
	URL         string   `json:"url"          kit:"url" table:",truncate"`
}

// Answer is one answer to a Zhihu question (回答).
// Requires session cookie.
type Answer struct {
	ID            int64  `json:"id"`
	QuestionID    int64  `json:"question_id"`
	QuestionTitle string `json:"question_title"`
	Author        string `json:"author"`
	AuthorToken   string `json:"author_token"`
	Excerpt       string `json:"excerpt"        table:",truncate"`
	Content       string `json:"content"        table:",truncate"`
	Votes         int    `json:"votes"          table:",right"`
	Comments      int    `json:"comments"       table:",right"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
	URL           string `json:"url"            kit:"url" table:",truncate"`
}

// Article is a Zhihu column article (文章).
// Requires session cookie.
type Article struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Excerpt     string `json:"excerpt"      table:",truncate"`
	Content     string `json:"content"      table:",truncate"`
	Author      string `json:"author"`
	AuthorToken string `json:"author_token"`
	Votes       int    `json:"votes"        table:",right"`
	Comments    int    `json:"comments"     table:",right"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
	URL         string `json:"url"          kit:"url" table:",truncate"`
}

// User is a Zhihu user profile (用户).
// Requires session cookie.
type User struct {
	URLToken    string `json:"url_token"`
	Name        string `json:"name"`
	Headline    string `json:"headline"      table:",truncate"`
	Description string `json:"description"   table:",truncate"`
	Gender      string `json:"gender"`
	Followers   int    `json:"followers"     table:",right"`
	Following   int    `json:"following"     table:",right"`
	Answers     int    `json:"answers"       table:",right"`
	Articles    int    `json:"articles"      table:",right"`
	Questions   int    `json:"questions"     table:",right"`
	Votes       int    `json:"votes"         table:",right"`
	Thanked     int    `json:"thanked"       table:",right"`
	AvatarURL   string `json:"avatar_url"    table:",truncate"`
	URL         string `json:"url"           kit:"url" table:",truncate"`
}

// SearchResult is one hit from a Zhihu search (搜索).
// Requires session cookie.
type SearchResult struct {
	Rank        int    `json:"rank"`
	Type        string `json:"type"`         // question, answer, article, zvideo, user
	ID          int64  `json:"id"`
	Title       string `json:"title"         table:",truncate"`
	Excerpt     string `json:"excerpt"       table:",truncate"`
	Author      string `json:"author"`
	AuthorToken string `json:"author_token"`
	Votes       int    `json:"votes"         table:",right"`
	URL         string `json:"url"           kit:"url" table:",truncate"`
}

// --- wire types (unexported, only used for JSON decoding) ---

type hotListResponse struct {
	Data []hotListItem `json:"data"`
}

type hotListItem struct {
	DetailText string        `json:"detail_text"`
	Target     hotListTarget `json:"target"`
}

type hotListTarget struct {
	ID            int64  `json:"id"`
	Title         string `json:"title"`
	Excerpt       string `json:"excerpt"`
	AnswerCount   int    `json:"answer_count"`
	FollowerCount int    `json:"follower_count"`
}

type suggestResponse struct {
	Suggest []suggestItem `json:"suggest"`
}

type suggestItem struct {
	Query string `json:"query"`
}

type wireTopic struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type wireQuestion struct {
	ID            int64       `json:"id"`
	Title         string      `json:"title"`
	Excerpt       string      `json:"excerpt"`
	Detail        string      `json:"detail"`
	AnswerCount   int         `json:"answer_count"`
	CommentCount  int         `json:"comment_count"`
	FollowerCount int         `json:"follower_count"`
	ViewCount     int64       `json:"view_count"`
	Author        wireAuthor  `json:"author"`
	Topics        []wireTopic `json:"topics"`
	Created       int64       `json:"created"`
	UpdatedTime   int64       `json:"updated_time"`
	IsClosed      bool        `json:"is_closed"`
}

type wireAuthor struct {
	Name     string `json:"name"`
	URLToken string `json:"url_token"`
}

type wireAnswerList struct {
	Data   []wireAnswer   `json:"data"`
	Paging wirePaging     `json:"paging"`
}

type wireAnswer struct {
	ID          int64      `json:"id"`
	Author      wireAuthor `json:"author"`
	Content     string     `json:"content"`
	Excerpt     string     `json:"excerpt"`
	VoteupCount int        `json:"voteup_count"`
	CommentCount int       `json:"comment_count"`
	CreatedTime int64      `json:"created_time"`
	UpdatedTime int64      `json:"updated_time"`
	Question    wireAnswerQuestion `json:"question"`
}

type wireAnswerQuestion struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

type wirePaging struct {
	IsEnd  bool   `json:"is_end"`
	Next   string `json:"next"`
	Totals int    `json:"totals"`
}

type wireArticle struct {
	ID           int64      `json:"id"`
	Title        string     `json:"title"`
	Content      string     `json:"content"`
	Excerpt      string     `json:"excerpt"`
	VoteupCount  int        `json:"voteup_count"`
	CommentCount int        `json:"comment_count"`
	Author       wireAuthor `json:"author"`
	Created      int64      `json:"created"`
	Updated      int64      `json:"updated"`
}

type wireUser struct {
	URLToken       string `json:"url_token"`
	Name           string `json:"name"`
	Headline       string `json:"headline"`
	Description    string `json:"description"`
	Gender         int    `json:"gender"` // 1=male, 0=female, -1=unknown
	FollowerCount  int    `json:"follower_count"`
	FollowingCount int    `json:"following_count"`
	AnswerCount    int    `json:"answer_count"`
	ArticlesCount  int    `json:"articles_count"`
	QuestionCount  int    `json:"question_count"`
	VoteupCount    int    `json:"voteup_count"`
	ThankedCount   int    `json:"thanked_Count"` // Zhihu uses capital C
	AvatarURL      string `json:"avatar_url"`
}

type wireSearchResponse struct {
	Data   []wireSearchItem `json:"data"`
	Paging wirePaging       `json:"paging"`
}

type wireSearchItem struct {
	Type   string          `json:"type"`
	Object wireSearchObject `json:"object"`
}

type wireSearchObject struct {
	Type        string     `json:"type"`
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Excerpt     string     `json:"excerpt"`
	Name        string     `json:"name"`        // for user type
	Author      wireAuthor `json:"author"`      // for answer/article
	VoteupCount int        `json:"voteup_count"` // for answer/article
}
