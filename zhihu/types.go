package zhihu

// HotItem is one entry from the Zhihu hot list (热榜).
type HotItem struct {
	Rank    int    `json:"rank"`
	Title   string `json:"title"`
	Heat    string `json:"heat"`    // e.g. "951 万热度"
	Answers int    `json:"answers"` // answer_count
	URL     string `json:"url"`     // https://www.zhihu.com/question/{id}
}

// Suggestion is one autocomplete result from the Zhihu search suggestion API.
type Suggestion struct {
	Rank  int    `json:"rank"`
	Query string `json:"query"` // suggested search string
}

// unexported: only used inside zhihu.go for JSON decode

type hotListResponse struct {
	Data []hotListItem `json:"data"`
}

type hotListItem struct {
	DetailText string        `json:"detail_text"`
	Target     hotListTarget `json:"target"`
}

type hotListTarget struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	AnswerCount int    `json:"answer_count"`
}

type suggestResponse struct {
	Suggest []suggestItem `json:"suggest"`
}

type suggestItem struct {
	Query string `json:"query"`
}
