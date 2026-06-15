package zhihu

import "testing"

func TestParseQuestionID(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{"12345", "12345", true},
		{"https://www.zhihu.com/question/12345", "12345", true},
		{"https://www.zhihu.com/question/12345/answer/678", "12345", true},
		{"", "", false},
		{"zhangsan", "", false},
	}
	for _, tc := range cases {
		got, err := ParseQuestionID(tc.in)
		if tc.ok && (err != nil || got != tc.want) {
			t.Errorf("ParseQuestionID(%q) = (%q, %v), want (%q, nil)", tc.in, got, err, tc.want)
		}
		if !tc.ok && err == nil {
			t.Errorf("ParseQuestionID(%q) succeeded, want error", tc.in)
		}
	}
}

func TestParseAnswerID(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{"678", "678", true},
		{"https://www.zhihu.com/answer/678", "678", true},
		{"https://www.zhihu.com/question/12345/answer/678", "678", true},
		{"", "", false},
	}
	for _, tc := range cases {
		got, err := ParseAnswerID(tc.in)
		if tc.ok && (err != nil || got != tc.want) {
			t.Errorf("ParseAnswerID(%q) = (%q, %v), want (%q, nil)", tc.in, got, err, tc.want)
		}
		if !tc.ok && err == nil {
			t.Errorf("ParseAnswerID(%q) succeeded, want error", tc.in)
		}
	}
}

func TestParseArticleID(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{"111222", "111222", true},
		{"https://zhuanlan.zhihu.com/p/111222", "111222", true},
		{"https://www.zhihu.com/p/111222", "111222", true},
		{"", "", false},
	}
	for _, tc := range cases {
		got, err := ParseArticleID(tc.in)
		if tc.ok && (err != nil || got != tc.want) {
			t.Errorf("ParseArticleID(%q) = (%q, %v), want (%q, nil)", tc.in, got, err, tc.want)
		}
		if !tc.ok && err == nil {
			t.Errorf("ParseArticleID(%q) succeeded, want error", tc.in)
		}
	}
}

func TestParseUserToken(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{"zhangsan", "zhangsan", true},
		{"@zhangsan", "zhangsan", true},
		{"https://www.zhihu.com/people/zhangsan", "zhangsan", true},
		{"12345678", "12345678", true},
		{"", "", false},
	}
	for _, tc := range cases {
		got, err := ParseUserToken(tc.in)
		if tc.ok && (err != nil || got != tc.want) {
			t.Errorf("ParseUserToken(%q) = (%q, %v), want (%q, nil)", tc.in, got, err, tc.want)
		}
		if !tc.ok && err == nil {
			t.Errorf("ParseUserToken(%q) succeeded, want error", tc.in)
		}
	}
}
