package main

import "testing"

// The prompt exists to stop an agent rewriting a customer's published words
// without a person seeing the change. It must not fire where nobody can answer:
// a piped or CI invocation would hang forever instead of protecting anything.
func TestConfirmPatchSkipsPromptWhenExplicitlyApproved(t *testing.T) {
	for _, flag := range []string{"--yes", "-y"} {
		t.Run(flag, func(t *testing.T) {
			if !confirmPatch("before", "after", []string{"content", "update", "abc", flag}) {
				t.Fatal("expected an explicit approval to skip the prompt")
			}
		})
	}
}

func TestTruncateForPromptCollapsesAndCaps(t *testing.T) {
	if got := truncateForPrompt("  여러   줄\n한 문장  "); got != "여러 줄 한 문장" {
		t.Fatalf("got %q", got)
	}

	long := make([]byte, 600)
	for i := range long {
		long[i] = 'a'
	}
	got := truncateForPrompt(string(long))
	if len([]rune(got)) != 241 {
		t.Fatalf("expected 240 chars plus an ellipsis, got %d", len([]rune(got)))
	}
}
