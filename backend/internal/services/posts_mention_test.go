package services

import (
	"reflect"
	"testing"
)

func TestParseMentions_HappyPath(t *testing.T) {
	got := parseMentions("hi @alice and @bob, also @alice again", 10)
	want := []string{"alice", "bob"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestParseMentions_LimitTruncates(t *testing.T) {
	// 用户名最小 3 字符(领域 user.md username 正则要求)
	body := ""
	users := []string{"usr01", "usr02", "usr03", "usr04", "usr05", "usr06", "usr07", "usr08", "usr09", "usr10", "usr11"}
	for _, u := range users {
		body += "@" + u + " "
	}
	got := parseMentions(body, 10)
	if len(got) != 10 {
		t.Fatalf("expected 10 mentions, got %d (%v)", len(got), got)
	}
	if got[0] != "usr01" || got[9] != "usr10" {
		t.Fatalf("expected order usr01..usr10, got %v", got)
	}
}

func TestParseMentions_TooShort(t *testing.T) {
	// 用户名 < 3 字符不命中
	got := parseMentions("hi @ab", 10)
	if len(got) != 0 {
		t.Fatalf("expected 0, got %v", got)
	}
}

func TestParseMentions_NoMentions(t *testing.T) {
	if got := parseMentions("just plain text", 10); len(got) != 0 {
		t.Fatalf("expected 0, got %v", got)
	}
}
