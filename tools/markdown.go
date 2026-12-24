package main

// renderMarkdown turns the text of a story into HTML for webtrees: exactly what
// stories use (GESCHICHTEN-PROMPT.md) - paragraphs, headings, a picture alone in
// its paragraph as a figure with caption, a video of YouTube or Vimeo in a picture's place
// as a figure with a link marked "video" (the app plays it there, a booklet prints
// its name and address), quotations, italics and bold, and a
// link to another story as <a href="G:<schluessel>"> (the app makes it its
// own address). All text is escaped; no other markup gets through.

import (
	"html"
	"regexp"
	"strings"
)

var (
	boldRe    = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	lexLinkRe = regexp.MustCompile(`\[([^\]]+)\]\(L:([a-z0-9]+(?:-[a-z0-9]+)*)\)`)
	italicRe  = regexp.MustCompile(`\*([^*]+)\*`)
)

func inlineMarkdown(s string) string {
	s = html.EscapeString(s)
	s = storyLinkRe.ReplaceAllString(s, `<a href="G:$2">$1</a>`)
	s = lexLinkRe.ReplaceAllString(s, `<a href="L:$2">$1</a>`)
	s = boldRe.ReplaceAllString(s, "<strong>$1</strong>")
	return italicRe.ReplaceAllString(s, "<em>$1</em>")
}

func renderMarkdown(md string) string {
	var b strings.Builder
	for _, p := range paragraphs(md) {
		t := p.text
		switch {
		case imageParaRe.MatchString(t):
			m := imageParaRe.FindStringSubmatch(t)
			if id := videoID(m[2]); id != "" {
				b.WriteString(`<figure><a class="video" href="` + videoURL(id) + `">` + inlineMarkdown(m[1]) + "</a></figure>\n")
				continue
			}
			alt, src := html.EscapeString(m[1]), html.EscapeString(m[2])
			b.WriteString(`<figure><img src="` + src + `" alt="` + alt + `"><figcaption>` + inlineMarkdown(m[1]) + "</figcaption></figure>\n")
		case strings.HasPrefix(t, "#"):
			level := len(t) - len(strings.TrimLeft(t, "#"))
			if level > 6 || !strings.HasPrefix(t[level:], " ") {
				b.WriteString("<p>" + inlineMarkdown(t) + "</p>\n")
				continue
			}
			tag := "h" + string(rune('0'+level))
			b.WriteString("<" + tag + ">" + inlineMarkdown(strings.TrimSpace(t[level:])) + "</" + tag + ">\n")
		case t == "---" || t == "***":
			b.WriteString("<hr>\n")
		case strings.HasPrefix(t, ">"):
			var lines []string
			for _, l := range strings.Split(t, "\n") {
				lines = append(lines, strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l), ">")))
			}
			b.WriteString("<blockquote><p>" + inlineMarkdown(strings.Join(lines, "\n")) + "</p></blockquote>\n")
		default:
			b.WriteString("<p>" + inlineMarkdown(t) + "</p>\n")
		}
	}
	return b.String()
}
