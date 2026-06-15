package zhihu

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

var tagRE = regexp.MustCompile(`<[^>]+>`)

// stripHTML removes HTML tags from Zhihu content and collapses whitespace.
func stripHTML(s string) string {
	s = strings.ReplaceAll(s, "<br />", " ")
	s = strings.ReplaceAll(s, "<br/>", " ")
	s = strings.ReplaceAll(s, "<br>", " ")
	s = strings.ReplaceAll(s, "</p>", " ")
	s = strings.ReplaceAll(s, "</li>", " ")
	s = tagRE.ReplaceAllString(s, "")
	return strings.Join(strings.Fields(s), " ")
}

// unixTime converts a Unix timestamp (seconds) to "2006-01-02 15:04:05" UTC.
func unixTime(ts int64) string {
	if ts == 0 {
		return ""
	}
	return time.Unix(ts, 0).UTC().Format("2006-01-02 15:04:05")
}

// genderStr converts the Zhihu gender int to a readable string.
func genderStr(g int) string {
	switch g {
	case 1:
		return "male"
	case 0:
		return "female"
	default:
		return "unknown"
	}
}

func questionFrom(w wireQuestion) Question {
	return Question{
		ID:        w.ID,
		Title:     w.Title,
		Detail:    stripHTML(w.Detail),
		Answers:   w.AnswerCount,
		Comments:  w.CommentCount,
		Followers: w.FollowerCount,
		Views:     w.ViewCount,
		Author:    w.Author.Name,
		CreatedAt: unixTime(w.Created),
		UpdatedAt: unixTime(w.UpdatedTime),
		IsClosed:  w.IsClosed,
		URL:       fmt.Sprintf("https://www.zhihu.com/question/%d", w.ID),
	}
}

func answerFrom(w wireAnswer) Answer {
	content := stripHTML(w.Content)
	if content == "" {
		content = w.Excerpt
	}
	return Answer{
		ID:            w.ID,
		QuestionID:    w.Question.ID,
		QuestionTitle: w.Question.Title,
		Author:        w.Author.Name,
		AuthorToken:   w.Author.URLToken,
		Content:       content,
		Votes:         w.VoteupCount,
		Comments:      w.CommentCount,
		CreatedAt:     unixTime(w.CreatedTime),
		UpdatedAt:     unixTime(w.UpdatedTime),
		URL:           fmt.Sprintf("https://www.zhihu.com/question/%d/answer/%d", w.Question.ID, w.ID),
	}
}

func answerFromSingle(w wireAnswer, qid int64) Answer {
	// single-answer endpoint doesn't populate w.Question; use qid from the URL
	if w.Question.ID == 0 {
		w.Question.ID = qid
	}
	return answerFrom(w)
}

func articleFrom(w wireArticle) Article {
	content := stripHTML(w.Content)
	if content == "" {
		content = w.Excerpt
	}
	return Article{
		ID:          w.ID,
		Title:       w.Title,
		Content:     content,
		Author:      w.Author.Name,
		AuthorToken: w.Author.URLToken,
		Votes:       w.VoteupCount,
		Comments:    w.CommentCount,
		CreatedAt:   unixTime(w.Created),
		UpdatedAt:   unixTime(w.Updated),
		URL:         fmt.Sprintf("https://zhuanlan.zhihu.com/p/%d", w.ID),
	}
}

func userFrom(w wireUser) User {
	return User{
		URLToken:    w.URLToken,
		Name:        w.Name,
		Headline:    w.Headline,
		Description: w.Description,
		Gender:      genderStr(w.Gender),
		Followers:   w.FollowerCount,
		Following:   w.FollowingCount,
		Answers:     w.AnswerCount,
		Articles:    w.ArticlesCount,
		Questions:   w.QuestionCount,
		Votes:       w.VoteupCount,
		URL:         "https://www.zhihu.com/people/" + w.URLToken,
	}
}

func searchResultFrom(w wireSearchItem, rank int) SearchResult {
	o := w.Object
	title := o.Title
	if title == "" {
		title = o.Name // user type uses name not title
	}
	url := objectURL(o)
	return SearchResult{
		Rank:    rank,
		Type:    o.Type,
		ID:      o.ID,
		Title:   title,
		Excerpt: stripHTML(o.Excerpt),
		URL:     url,
	}
}

func objectURL(o wireSearchObject) string {
	switch o.Type {
	case "question":
		return fmt.Sprintf("https://www.zhihu.com/question/%d", o.ID)
	case "answer":
		return fmt.Sprintf("https://www.zhihu.com/answer/%d", o.ID)
	case "article":
		return fmt.Sprintf("https://zhuanlan.zhihu.com/p/%d", o.ID)
	case "user":
		return "https://www.zhihu.com/people/" + o.Name
	default:
		return fmt.Sprintf("https://www.zhihu.com/question/%d", o.ID)
	}
}
