package models

import (
	"regexp"
	"strings"

	"github.com/microcosm-cc/bluemonday"
)

// Yang diizinkan hanya yang bisa dibuat editor artikel. Daftar yang sama ada di clean() di frontend/src/lib/wordpress.ts.
var (
	articlePolicy = newArticlePolicy()
	textPolicy    = bluemonday.StrictPolicy()
)

func newArticlePolicy() *bluemonday.Policy {
	color := regexp.MustCompile(`(?i)^(#[0-9a-f]{3,8}|rgba?\([0-9.,% ]+\))$`)
	font := regexp.MustCompile(`^[\w ,"'-]+$`)

	p := bluemonday.NewPolicy()
	p.AllowElements("h1", "h2", "h3", "h4", "p", "br", "hr", "strong", "b", "em", "i", "u", "s", "del",
		"ul", "ol", "li", "blockquote", "pre", "code", "span", "mark", "table", "thead", "tbody", "tr", "th", "td")
	p.AllowURLSchemes("http", "https", "mailto", "tel")
	p.AllowRelativeURLs(true)
	p.RequireParseableURLs(true)
	p.RequireNoFollowOnLinks(false)
	p.AllowAttrs("href").OnElements("a")
	p.AllowAttrs("src").OnElements("img")
	p.AllowAttrs("alt", "title").Matching(bluemonday.Paragraph).OnElements("img")
	p.AllowAttrs("start").Matching(bluemonday.Integer).OnElements("ol")
	p.AllowNoAttrs().OnElements("span", "mark")
	p.AllowStyles("color").Matching(color).OnElements("span")
	p.AllowStyles("font-family").Matching(font).OnElements("span")
	p.AllowStyles("background-color").Matching(color).OnElements("mark")
	p.AllowStyles("text-align").MatchingEnum("left", "center", "right", "justify").OnElements("p", "h1", "h2", "h3", "h4")
	return p
}

// SanitizeHTML membuang script, event handler, link javascript:, dan style di luar daftar.
func SanitizeHTML(src string) string { return strings.TrimSpace(articlePolicy.Sanitize(src)) }

// hasContent: editor yang kosong tetap mengirim <p></p>.
func hasContent(html string) bool {
	return strings.Contains(html, "<img") || strings.Trim(textPolicy.Sanitize(html), " \n\t\u00a0") != ""
}
