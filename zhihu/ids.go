package zhihu

import (
	"fmt"
	"net/url"
	"strings"
)

// ParseQuestionID is the exported form for tests and ops.
func ParseQuestionID(input string) (string, error) { return parseQuestionID(input) }

// parseQuestionID extracts a numeric question ID from a bare id or URL.
// Accepted forms:
//
//	12345
//	https://www.zhihu.com/question/12345
//	https://www.zhihu.com/question/12345/answer/678
func parseQuestionID(input string) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", fmt.Errorf("question id is required")
	}
	if !strings.Contains(input, "/") {
		if !isNumeric(input) {
			return "", fmt.Errorf("question id must be numeric or a zhihu.com/question/ID URL; got %q", input)
		}
		return input, nil
	}
	u, err := url.Parse(input)
	if err != nil {
		return "", fmt.Errorf("invalid URL %q: %w", input, err)
	}
	seg := strings.Split(strings.TrimPrefix(u.Path, "/"), "/")
	for i, s := range seg {
		if s == "question" && i+1 < len(seg) && isNumeric(seg[i+1]) {
			return seg[i+1], nil
		}
	}
	last := seg[len(seg)-1]
	if isNumeric(last) {
		return last, nil
	}
	return "", fmt.Errorf("cannot extract a numeric question id from %q", input)
}

// ParseAnswerID is the exported form for tests and ops.
func ParseAnswerID(input string) (string, error) { return parseAnswerID(input) }

// parseAnswerID extracts a numeric answer ID from a bare id or URL.
// Accepted forms:
//
//	678
//	https://www.zhihu.com/question/12345/answer/678
//	https://www.zhihu.com/answer/678
func parseAnswerID(input string) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", fmt.Errorf("answer id is required")
	}
	if !strings.Contains(input, "/") {
		if !isNumeric(input) {
			return "", fmt.Errorf("answer id must be numeric or a zhihu answer URL; got %q", input)
		}
		return input, nil
	}
	u, err := url.Parse(input)
	if err != nil {
		return "", fmt.Errorf("invalid URL %q: %w", input, err)
	}
	seg := strings.Split(strings.TrimPrefix(u.Path, "/"), "/")
	for i, s := range seg {
		if s == "answer" && i+1 < len(seg) && isNumeric(seg[i+1]) {
			return seg[i+1], nil
		}
	}
	last := seg[len(seg)-1]
	if isNumeric(last) {
		return last, nil
	}
	return "", fmt.Errorf("cannot extract a numeric answer id from %q", input)
}

// ParseArticleID is the exported form for tests and ops.
func ParseArticleID(input string) (string, error) { return parseArticleID(input) }

// parseArticleID extracts a numeric article ID from a bare id or URL.
// Accepted forms:
//
//	111222
//	https://zhuanlan.zhihu.com/p/111222
//	https://www.zhihu.com/p/111222
func parseArticleID(input string) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", fmt.Errorf("article id is required")
	}
	if !strings.Contains(input, "/") {
		if !isNumeric(input) {
			return "", fmt.Errorf("article id must be numeric or a zhihu article URL; got %q", input)
		}
		return input, nil
	}
	u, err := url.Parse(input)
	if err != nil {
		return "", fmt.Errorf("invalid URL %q: %w", input, err)
	}
	seg := strings.Split(strings.TrimPrefix(u.Path, "/"), "/")
	for i, s := range seg {
		if s == "p" && i+1 < len(seg) && isNumeric(seg[i+1]) {
			return seg[i+1], nil
		}
	}
	last := seg[len(seg)-1]
	if isNumeric(last) {
		return last, nil
	}
	return "", fmt.Errorf("cannot extract a numeric article id from %q", input)
}

// ParseUserToken is the exported form for tests and ops.
func ParseUserToken(input string) (string, error) { return parseUserToken(input) }

// parseUserToken extracts a Zhihu url_token (slug) or numeric user ID.
// Accepted forms:
//
//	zhangsan
//	12345678
//	https://www.zhihu.com/people/zhangsan
//	https://www.zhihu.com/people/12345678
func parseUserToken(input string) (string, error) {
	input = strings.TrimSpace(input)
	// strip @prefix if present
	input = strings.TrimPrefix(input, "@")
	if input == "" {
		return "", fmt.Errorf("user token is required")
	}
	if !strings.Contains(input, "/") {
		return input, nil
	}
	u, err := url.Parse(input)
	if err != nil {
		return "", fmt.Errorf("invalid URL %q: %w", input, err)
	}
	seg := strings.Split(strings.TrimPrefix(u.Path, "/"), "/")
	for i, s := range seg {
		if s == "people" && i+1 < len(seg) && seg[i+1] != "" {
			return seg[i+1], nil
		}
	}
	last := seg[len(seg)-1]
	if last != "" {
		return last, nil
	}
	return "", fmt.Errorf("cannot extract a user token from %q", input)
}

func isNumeric(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
