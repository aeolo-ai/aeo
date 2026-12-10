package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestPageInputFilePreservesHTMLAndRevision(t *testing.T) {
	payload := `{"expectedRevision":6,"bodyHtml":"<h1>Title</h1>\n<p>$5 and quotes</p>"}`
	path := filepath.Join(t.TempDir(), "page.json")
	if err := os.WriteFile(path, []byte(payload), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := pageInputArgs([]string{"page", "update", "page-id", "--input-file", path, "--channel-id", "channel"})
	if err != nil || !reflect.DeepEqual(got, []string{"page", "update", "page-id", "--input-json", payload, "--channel-id", "channel"}) {
		t.Fatalf("%v %v", got, err)
	}
	if _, err = pageInputArgs([]string{"page", "create", "--input-file", path, "--input-json", "{}"}); err == nil {
		t.Fatal("ambiguous input accepted")
	}
}

func TestPagesPublishPreservesReviewedRevision(t *testing.T) {
	payload := `{"expectedRevision":6}`
	path := filepath.Join(t.TempDir(), "publish.json")
	if err := os.WriteFile(path, []byte(payload), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := pageInputArgs([]string{"page", "publish", "page-id", "--input-file", path, "--channel-id", "channel"})
	if err != nil || !reflect.DeepEqual(got, []string{"page", "publish", "page-id", "--input-json", payload, "--channel-id", "channel"}) {
		t.Fatalf("%v %v", got, err)
	}
	for _, command := range []string{"publication get <id>", "publish <id>", "WordPress", "Shopify", "managed proxy", "expectedRevision"} {
		if !strings.Contains(pagesUsage, command) {
			t.Errorf("help must describe %s", command)
		}
	}
}
