package main

import (
	"reflect"
	"testing"
)

func TestWithPromptText(t *testing.T) {
	got := withPromptText([]string{"content", "generate", "--prompt-file", "brief.md", "--locales", "en,ja"}, "the brief")
	want := []string{"content", "generate", "--locales", "en,ja", "--prompt", "the brief"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("withPromptText = %v, want %v", got, want)
	}
	got = withPromptText([]string{"content", "generate", "--prompt=x", "--article-length", "long"}, "x")
	want = []string{"content", "generate", "--article-length", "long", "--prompt", "x"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("withPromptText inline = %v, want %v", got, want)
	}
}
