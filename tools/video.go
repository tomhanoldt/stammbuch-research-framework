package main

// A video of YouTube or Vimeo: which video an address means. A story shows one as it shows a
// picture (`![what it shows](https://www.youtube.com/watch?v=<id>)`, alone in its paragraph), a
// media object of the tree names one as its file (`1 FILE https://…`). The app turns the address
// into the video's id the same way and plays it only when a reader asks (its docs/architecture.md).
// The id of a video of YouTube is YouTube's own; that of one of Vimeo is "vimeo:" and its number,
// and for one that is not listed there ":" and its key. Only the addresses the two give for one
// video count; anything else is no video.

import (
	"regexp"
	"strings"
)

const (
	tubeIDPattern   = `([A-Za-z0-9_-]{11})`
	vimeoNumPattern = `([0-9]{4,12})`
	vimeoKeyPattern = `([A-Za-z0-9]{6,20})`
	vimeoPrefix     = "vimeo:"
)

var (
	youtubeRe = regexp.MustCompile(`^https://(?:` +
		`(?:www\.|m\.)?youtube\.com/watch\?(?:[^#]*&)?v=` + tubeIDPattern + `(?:[&#].*)?` +
		`|(?:www\.|m\.)?youtube\.com/(?:embed|shorts|live)/` + tubeIDPattern + `(?:[?#].*)?` +
		`|www\.youtube-nocookie\.com/embed/` + tubeIDPattern + `(?:[?#].*)?` +
		`|youtu\.be/` + tubeIDPattern + `(?:[?#].*)?` +
		`)$`)
	vimeoRe = regexp.MustCompile(`^https://(?:` +
		`(?:www\.)?vimeo\.com/(?:channels/[A-Za-z0-9_-]+/)?` + vimeoNumPattern + `(?:/` + vimeoKeyPattern + `)?` +
		`|player\.vimeo\.com/video/` + vimeoNumPattern +
		`)(\?[^#]*)?(?:#.*)?$`)
	vimeoKeyInQueryRe = regexp.MustCompile(`[?&]h=` + vimeoKeyPattern + `(?:&|$)`)
)

// videoID is the id of the video an address means, "" when it is none.
func videoID(url string) string {
	if m := youtubeRe.FindStringSubmatch(url); m != nil {
		for _, id := range m[1:] {
			if id != "" {
				return id
			}
		}
	}
	m := vimeoRe.FindStringSubmatch(url)
	if m == nil {
		return ""
	}
	number, key := m[1], m[2]
	if number == "" {
		number = m[3]
	}
	if q := vimeoKeyInQueryRe.FindStringSubmatch(m[4]); key == "" && q != nil {
		key = q[1]
	}
	if key != "" {
		return vimeoPrefix + number + ":" + key
	}
	return vimeoPrefix + number
}

// videoURL is the plain address of a video (`id` as videoID gives it), as it is written out for readers.
func videoURL(id string) string {
	rest, ok := strings.CutPrefix(id, vimeoPrefix)
	if !ok {
		return "https://www.youtube.com/watch?v=" + id
	}
	return "https://vimeo.com/" + strings.Replace(rest, ":", "/", 1)
}

// isWeb tells an address on the web from a file of the folder.
func isWeb(link string) bool {
	return strings.HasPrefix(link, "http://") || strings.HasPrefix(link, "https://")
}
