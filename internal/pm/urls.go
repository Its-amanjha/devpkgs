package pm

import (
	"fmt"
	"net/url"
	"strings"
)

// escapeRegistryPath escapes a package name for use as a registry URL path
// segment. Characters that npm and PyPI names are allowed to contain are kept
// as-is, including '@' and '/' so scoped npm packages like "@babel/core" still
// resolve; every other byte is percent-encoded so free-form input cannot
// truncate the URL or inject extra query parameters.
func escapeRegistryPath(name string) string {
	var b strings.Builder
	b.Grow(len(name))
	for i := 0; i < len(name); i++ {
		c := name[i]
		switch {
		case c >= 'a' && c <= 'z',
			c >= 'A' && c <= 'Z',
			c >= '0' && c <= '9',
			c == '-', c == '_', c == '.', c == '~', c == '@', c == '/':
			b.WriteByte(c)
		default:
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

// npmSearchURL builds the npm registry search endpoint for a free-form query.
func npmSearchURL(query string) string {
	return "https://registry.npmjs.org/-/v1/search?text=" + url.QueryEscape(query) + "&size=25"
}

// npmLatestURL builds the npm latest-version metadata endpoint for a package.
func npmLatestURL(pkg string) string {
	return "https://registry.npmjs.org/" + escapeRegistryPath(pkg) + "/latest"
}

// pypiJSONURL builds the PyPI JSON endpoint for a project name.
func pypiJSONURL(name string) string {
	return "https://pypi.org/pypi/" + escapeRegistryPath(name) + "/json"
}
