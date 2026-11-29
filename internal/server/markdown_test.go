package server

import "testing"

func TestRenderMarkdown(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"plain text", "Great show", "<p>Great show</p>"},
		{"empty", "", ""},
		{"escapes html", `<script>alert("x")</script> & co`, "<p>&lt;script&gt;alert(&#34;x&#34;)&lt;/script&gt; &amp; co</p>"},
		{"line breaks", "line one\nline two\r\nline three", "<p>line one<br>line two<br>line three</p>"},
		{"paragraphs", "first\n\n\nsecond", "<p>first</p><p>second</p>"},

		{"bold", "a **loud** set", "<p>a <strong>loud</strong> set</p>"},
		{"italic", "an *encore*", "<p>an <em>encore</em></p>"},
		{"underline", "the _best_ night", "<p>the <u>best</u> night</p>"},
		{"nested", "**very *loud* set**", "<p><strong>very <em>loud</em> set</strong></p>"},
		{"intra-word bold", "un**believ**able", "<p>un<strong>believ</strong>able</p>"},
		{"snake_case untouched", "file my_band_notes.txt", "<p>file my_band_notes.txt</p>"},
		{"underline next to punctuation", "(_quiet_), please", "<p>(<u>quiet</u>), please</p>"},
		{"unclosed markers", "**half *open _none", "<p>**half *open _none</p>"},
		{"spaced asterisks", "2 * 3 * 4", "<p>2 * 3 * 4</p>"},
		{"marker after space not closing", "*a *b", "<p>*a *b</p>"},

		{"link", "see [the site](https://example.com/x?a=1&b=2)", `<p>see <a href="https://example.com/x?a=1&amp;b=2" target="_blank" rel="noopener noreferrer">the site</a></p>`},
		{"link with parentheses", "[Tool](https://en.wikipedia.org/wiki/Tool_(band)) rules", `<p><a href="https://en.wikipedia.org/wiki/Tool_(band)" target="_blank" rel="noopener noreferrer">Tool</a> rules</p>`},
		{"link url keeps markers", "[x](https://e.com/a_b_c*d*)", `<p><a href="https://e.com/a_b_c*d*" target="_blank" rel="noopener noreferrer">x</a></p>`},
		{"formatted link text", "[**big** show](https://e.com)", `<p><a href="https://e.com" target="_blank" rel="noopener noreferrer"><strong>big</strong> show</a></p>`},
		{"site path link", "[Gravewarden](/bands/1)", `<p><a href="/bands/1">Gravewarden</a></p>`},
		{"mailto link", "[mail](mailto:a@b.nl)", `<p><a href="mailto:a@b.nl" target="_blank" rel="noopener noreferrer">mail</a></p>`},
		{"javascript link refused", "[x](javascript:alert(1))", "<p>[x](javascript:alert(1))</p>"},
		{"protocol-relative refused", "[x](//evil.example)", "<p>[x](//evil.example)</p>"},
		{"attribute injection escaped", `[x](https://e.com/"onmouseover="alert(1))`, `<p><a href="https://e.com/&#34;onmouseover=&#34;alert(1)" target="_blank" rel="noopener noreferrer">x</a></p>`},
		{"not a link", "[just brackets] and (parens)", "<p>[just brackets] and (parens)</p>"},

		{"bullet list", "- one\n* **two**\n-   three", "<ul><li>one</li><li><strong>two</strong></li><li>three</li></ul>"},
		{"numbered list", "1. one\n2) two", "<ol><li>one</li><li>two</li></ol>"},
		{"numbered list start", "3. three\n4. four", `<ol start="3"><li>three</li><li>four</li></ol>`},
		{"text around list", "Setlist:\n- Intro\n- Outro\nWhat a night", "<p>Setlist:</p><ul><li>Intro</li><li>Outro</li></ul><p>What a night</p>"},
		{"list kinds switch", "- a\n1. b", "<ul><li>a</li></ul><ol><li>b</li></ol>"},
		{"not list items", "-dash\n*italic* start\n2026.\n3.14 pi", "<p>-dash<br><em>italic</em> start<br>2026.<br>3.14 pi</p>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := string(renderMarkdown(tt.in)); got != tt.want {
				t.Errorf("renderMarkdown(%q)\n got: %s\nwant: %s", tt.in, got, tt.want)
			}
		})
	}
}
