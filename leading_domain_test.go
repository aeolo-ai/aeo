package main

import (
	"reflect"
	"testing"
)

func TestLiftLeadingDomainFlag(t *testing.T) {
	cases := []struct {
		name   string
		in     []string
		args   []string
		domain string
	}{
		{"short flag", []string{"-d", "dom", "content", "update", "c1", "--patch", "a>>>b"}, []string{"content", "update", "c1", "--patch", "a>>>b"}, "dom"},
		{"long flag", []string{"--domain", "dom", "image", "upload", "--file", "x.png"}, []string{"image", "upload", "--file", "x.png"}, "dom"},
		{"inline", []string{"--domain=dom", "image", "upload"}, []string{"image", "upload"}, "dom"},
		{"trailing flag untouched", []string{"content", "get", "c1", "-d", "dom"}, []string{"content", "get", "c1", "-d", "dom"}, ""},
		{"missing value left for the caller", []string{"-d"}, []string{"-d"}, ""},
		{"flag as value left for the caller", []string{"-d", "--help"}, []string{"-d", "--help"}, ""},
		{"empty", []string{}, []string{}, ""},
	}
	for _, c := range cases {
		args, domain := liftLeadingDomainFlag(c.in)
		if !reflect.DeepEqual(args, c.args) || domain != c.domain {
			t.Errorf("%s: got (%v, %q), want (%v, %q)", c.name, args, domain, c.args, c.domain)
		}
	}
}

// Content approval keeps its own normalisation: a leading -d moves behind the
// noun and verb there, so the lift must not see it and the proxy argv keeps it.
func TestLiftLeavesContentApprovalNormalisation(t *testing.T) {
	in := normalizeContentApprovalArgs([]string{"-d", "dom", "content", "approval", "get", "c1"})
	args, domain := liftLeadingDomainFlag(in)
	if domain != "" || !reflect.DeepEqual(args, []string{"content", "approval", "get", "-d", "dom", "c1"}) {
		t.Fatalf("got (%v, %q)", args, domain)
	}
}
