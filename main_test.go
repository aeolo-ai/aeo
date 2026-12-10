package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestWithBodyText(t *testing.T) {
	gotBodySpace := withBodyText([]string{"content", "update", "c1", "--body-file", "/tmp/b.md", "--title", "T"}, "<p>Body</p>")
	wantBody := []string{"content", "update", "c1", "--title", "T", "--body", "<p>Body</p>"}
	if !reflect.DeepEqual(gotBodySpace, wantBody) {
		t.Fatalf("withBodyText(space): got %v, want %v", gotBodySpace, wantBody)
	}

	gotBodyEq := withBodyText([]string{"content", "update", "c1", "--body-file=/tmp/b.md", "--body=old", "--title", "T"}, "<p>New</p>")
	wantBodyEq := []string{"content", "update", "c1", "--title", "T", "--body", "<p>New</p>"}
	if !reflect.DeepEqual(gotBodyEq, wantBodyEq) {
		t.Fatalf("withBodyText(equals): got %v, want %v", gotBodyEq, wantBodyEq)
	}
}

func TestBuildSelfUpdatePlanUsesRunningBinaryDirectory(t *testing.T) {
	plan, err := buildSelfUpdatePlan("/Users/example/.local/bin/aeo", func(path string) (string, error) {
		return path, nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if plan.Method != selfUpdateDirect {
		t.Fatalf("got method %q, want %q", plan.Method, selfUpdateDirect)
	}
	if plan.InstallDir != "/Users/example/.local/bin" {
		t.Fatalf("got install dir %q", plan.InstallDir)
	}
	if plan.ExecutablePath != "/Users/example/.local/bin/aeo" {
		t.Fatalf("got executable path %q", plan.ExecutablePath)
	}
}

func TestBuildSelfUpdatePlanDetectsHomebrewSymlink(t *testing.T) {
	plan, err := buildSelfUpdatePlan("/opt/homebrew/bin/aeo", func(string) (string, error) {
		return "/opt/homebrew/Cellar/aeo/2.3.3/bin/aeo", nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if plan.Method != selfUpdateHomebrew {
		t.Fatalf("got method %q, want %q", plan.Method, selfUpdateHomebrew)
	}
	if plan.InstallDir != "" {
		t.Fatalf("Homebrew update should not set an install dir: %q", plan.InstallDir)
	}
}

func TestBuildSelfUpdatePlanUsesStableHomebrewOptPath(t *testing.T) {
	plan, err := buildSelfUpdatePlan("/opt/homebrew/Cellar/aeo/2.3.3/bin/aeo", func(path string) (string, error) {
		return path, nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if plan.ExecutablePath != "/opt/homebrew/opt/aeo/bin/aeo" {
		t.Fatalf("got executable path %q", plan.ExecutablePath)
	}
}

func TestValidateInstalledVersion(t *testing.T) {
	if err := validateInstalledVersion("aeo 2.3.4 (native)\n", "2.3.4"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := validateInstalledVersion("aeo 2.3.3 (native)\n", "2.3.4"); err == nil || !strings.Contains(err.Error(), "2.3.3") {
		t.Fatalf("expected version mismatch, got %v", err)
	}
}

func TestFindAEOCopiesPreservesPathOrder(t *testing.T) {
	root := t.TempDir()
	first := filepath.Join(root, "first")
	second := filepath.Join(root, "second")
	for _, dir := range []string{first, second} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "aeo"), []byte("binary"), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	got := findAEOCopies(strings.Join([]string{first, second, first}, string(os.PathListSeparator)))
	want := []string{filepath.Join(first, "aeo"), filepath.Join(second, "aeo")}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}
