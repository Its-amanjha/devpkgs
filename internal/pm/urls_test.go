package pm

import (
	"strings"
	"testing"
)

func TestEscapeRegistryPath(t *testing.T) {
	cases := []struct{ in, want string }{
		{"express", "express"},
		{"@babel/core", "@babel/core"},
		{"@types/node", "@types/node"},
		{"flask", "flask"},
		{"python-dateutil", "python-dateutil"},
		{"a#b", "a%23b"},
		{"a&size=999", "a%26size%3D999"},
		{"a b", "a%20b"},
		{"a?x=1", "a%3Fx%3D1"},
		{"a%2e%2e", "a%252e%252e"},
		{"日本語", "%E6%97%A5%E6%9C%AC%E8%AA%9E"},
	}
	for _, c := range cases {
		if got := escapeRegistryPath(c.in); got != c.want {
			t.Errorf("escapeRegistryPath(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestNpmSearchURL(t *testing.T) {
	// A fragment in the query must not truncate the request, and an injected
	// parameter must not survive as a real parameter.
	got := npmSearchURL("a#b")
	if strings.Contains(got, "#") {
		t.Fatalf("query fragment leaked into URL: %q", got)
	}
	if !strings.HasSuffix(got, "&size=25") {
		t.Fatalf("size parameter lost: %q", got)
	}

	got = npmSearchURL("a&size=999")
	if strings.Contains(got, "&size=999") && !strings.Contains(got, "text=a%26size%3D999") {
		t.Fatalf("injected parameter reached the query string: %q", got)
	}

	// Plain queries stay readable.
	if got := npmSearchURL("react hooks"); !strings.HasSuffix(got, "text=react+hooks&size=25") {
		t.Fatalf("plain query mangled: %q", got)
	}
}

func TestRegistryMetadataURLs(t *testing.T) {
	if got := npmLatestURL("@babel/core"); got != "https://registry.npmjs.org/@babel/core/latest" {
		t.Errorf("npmLatestURL scoped = %q", got)
	}
	if got := npmLatestURL("a#b"); strings.Contains(got, "#") {
		t.Errorf("npmLatestURL leaked fragment: %q", got)
	}
	if got := pypiJSONURL("python-dateutil"); got != "https://pypi.org/pypi/python-dateutil/json" {
		t.Errorf("pypiJSONURL = %q", got)
	}
	if got := pypiJSONURL("a?x=1"); strings.Contains(got, "?") {
		t.Errorf("pypiJSONURL leaked query: %q", got)
	}
}
