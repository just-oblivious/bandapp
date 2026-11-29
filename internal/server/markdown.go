package server

import (
	"html"
	"html/template"
	"net/url"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// renderMarkdown converts a note to HTML. It supports a small subset of
// markdown, and leaves everything else as plain text:
//
//	**bold**  *italic*  _underline_  [text](url)
//	- item / * item     bullet list
//	1. item / 1) item   numbered list
//
// Line breaks are kept, and a blank line starts a new paragraph. All text is
// HTML-escaped, and links are only made for http, https and mailto URLs and
// paths on this site, so a note can't inject markup or scripts.
func renderMarkdown(s string) template.HTML {
	var b strings.Builder
	var para []string
	list := "" // the open list element: "ul", "ol" or ""

	flushPara := func() {
		if len(para) == 0 {
			return
		}
		b.WriteString("<p>")
		for i, line := range para {
			if i > 0 {
				b.WriteString("<br>")
			}
			renderInline(&b, line)
		}
		b.WriteString("</p>")
		para = nil
	}
	closeList := func() {
		if list != "" {
			b.WriteString("</")
			b.WriteString(list)
			b.WriteString(">")
			list = ""
		}
	}
	openList := func(tag, open string) {
		if list != tag {
			closeList()
			b.WriteString(open)
			list = tag
		}
	}

	for line := range strings.SplitSeq(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		switch item, n, kind := listItem(line); {
		case line == "":
			flushPara()
			closeList()
		case kind == "ul":
			flushPara()
			openList("ul", "<ul>")
			writeItem(&b, item)
		case kind == "ol":
			flushPara()
			open := "<ol>"
			if n != 1 {
				open = `<ol start="` + strconv.Itoa(n) + `">`
			}
			openList("ol", open)
			writeItem(&b, item)
		default:
			closeList()
			para = append(para, line)
		}
	}
	flushPara()
	closeList()

	return template.HTML(b.String()) //nolint:gosec // G203: renderInline/writeLink escape all text and vet URLs
}

func writeItem(b *strings.Builder, item string) {
	b.WriteString("<li>")
	renderInline(b, item)
	b.WriteString("</li>")
}

// listItem reports whether a trimmed line is a list item: kind "ul" for
// "- item" and "* item", "ol" for "1. item" and "1) item" with its number n.
func listItem(line string) (item string, n int, kind string) {
	if len(line) > 2 && (line[0] == '-' || line[0] == '*') && line[1] == ' ' {
		return strings.TrimSpace(line[2:]), 0, "ul"
	}
	digits := 0
	for digits < len(line) && digits < 9 && '0' <= line[digits] && line[digits] <= '9' {
		digits++
	}
	if digits > 0 && len(line) > digits+2 && (line[digits] == '.' || line[digits] == ')') && line[digits+1] == ' ' {
		n, _ := strconv.Atoi(line[:digits])
		return strings.TrimSpace(line[digits+2:]), n, "ol"
	}
	return "", 0, ""
}

// renderInline writes one line of text with bold, italic, underline and links.
// Markers without a matching closing marker are written as plain text.
func renderInline(b *strings.Builder, s string) {
	for i := 0; i < len(s); {
		switch {
		case s[i] == '[':
			if text, href, n, ok := parseLink(s[i:]); ok {
				writeLink(b, text, href)
				i += n
				continue
			}
		case strings.HasPrefix(s[i:], "**"):
			if inner, n, ok := delimited(s, i, "**", false); ok {
				wrap(b, "strong", inner)
				i += n
				continue
			}
		case s[i] == '*':
			if inner, n, ok := delimited(s, i, "*", false); ok {
				wrap(b, "em", inner)
				i += n
				continue
			}
		case s[i] == '_':
			if inner, n, ok := delimited(s, i, "_", true); ok {
				wrap(b, "u", inner)
				i += n
				continue
			}
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		b.WriteString(html.EscapeString(string(r)))
		i += size
	}
}

func wrap(b *strings.Builder, tag, inner string) {
	b.WriteString("<")
	b.WriteString(tag)
	b.WriteString(">")
	renderInline(b, inner)
	b.WriteString("</")
	b.WriteString(tag)
	b.WriteString(">")
}

// delimited finds the text between the marker at s[i] and its closing marker.
// The text must not start or end with a space. With wordEdges, the markers
// must also be at the edges of words, so snake_case names don't match. It
// returns the text and the length of the whole match, markers included.
func delimited(s string, i int, marker string, wordEdges bool) (inner string, n int, ok bool) {
	start := i + len(marker)
	if start >= len(s) || s[start] == ' ' {
		return "", 0, false
	}
	if wordEdges && i > 0 {
		if r, _ := utf8.DecodeLastRuneInString(s[:i]); isWordRune(r) {
			return "", 0, false
		}
	}
	for j := start + 1; j+len(marker) <= len(s); j++ {
		if !strings.HasPrefix(s[j:], marker) || s[j-1] == ' ' {
			continue
		}
		end := j + len(marker)
		if wordEdges && end < len(s) {
			if r, _ := utf8.DecodeRuneInString(s[end:]); isWordRune(r) {
				continue
			}
		}
		return s[start:j], end - i, true
	}
	return "", 0, false
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

// parseLink parses "[text](url)" at the start of s. Parentheses inside the URL
// must be balanced, as in https://en.wikipedia.org/wiki/Tool_(band).
func parseLink(s string) (text, href string, n int, ok bool) {
	k := strings.Index(s, "](")
	if k < 2 || strings.ContainsAny(s[1:k], "[]") {
		return "", "", 0, false
	}
	depth := 0
	for m := k + 2; m < len(s); m++ {
		switch s[m] {
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
				continue
			}
			href = strings.TrimSpace(s[k+2 : m])
			if href == "" {
				return "", "", 0, false
			}
			return s[1:k], href, m + 1, true
		}
	}
	return "", "", 0, false
}

// writeLink writes a link, or the markdown as plain text when the URL is not
// allowed. Links to other sites open in a new tab.
func writeLink(b *strings.Builder, text, href string) {
	external, ok := checkURL(href)
	if !ok {
		b.WriteString(html.EscapeString("[" + text + "](" + href + ")"))
		return
	}
	b.WriteString(`<a href="`)
	b.WriteString(html.EscapeString(href))
	b.WriteString(`"`)
	if external {
		b.WriteString(` target="_blank" rel="noopener noreferrer"`)
	}
	b.WriteString(">")
	renderInline(b, text)
	b.WriteString("</a>")
}

// checkURL allows http, https and mailto URLs, and paths on this site.
func checkURL(href string) (external, ok bool) {
	if strings.HasPrefix(href, "/") {
		return false, !strings.HasPrefix(href, "//") && !strings.HasPrefix(href, `/\`)
	}
	u, err := url.Parse(href)
	if err != nil {
		return false, false
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
		return true, u.Host != ""
	case "mailto":
		return true, u.Opaque != ""
	}
	return false, false
}
