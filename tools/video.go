package main

// A video of YouTube: which video an address means. A story shows one as it shows a picture
// (`![what it shows](https://www.youtube.com/watch?v=<id>)`, alone in its paragraph), a media
// object of the tree names one as its file (`1 FILE https://…`). The app turns the address into
// the video's id the same way and plays it only when a reader asks (its docs/architecture.md).
// Only the addresses YouTube itself gives for one video count; anything else is no video.

import "regexp"

const videoIDPattern = `([A-Za-z0-9_-]{11})`

var videoRe = regexp.MustCompile(`^https://(?:` +
	`(?:www\.|m\.)?youtube\.com/watch\?(?:[^#]*&)?v=` + videoIDPattern + `(?:[&#].*)?` +
	`|(?:www\.|m\.)?youtube\.com/(?:embed|shorts|live)/` + videoIDPattern + `(?:[?#].*)?` +
	`|www\.youtube-nocookie\.com/embed/` + videoIDPattern + `(?:[?#].*)?` +
	`|youtu\.be/` + videoIDPattern + `(?:[?#].*)?` +
	`)$`)

// videoID is the id of the video an address means, "" when it is none.
func videoID(url string) string {
	m := videoRe.FindStringSubmatch(url)
	for _, id := range m[min(1, len(m)):] {
		if id != "" {
			return id
		}
	}
	return ""
}

// videoURL is the plain address of a video, as it is written out for readers.
func videoURL(id string) string { return "https://www.youtube.com/watch?v=" + id }

// isWeb tells an address on the web from a file of the folder.
func isWeb(link string) bool {
	return len(link) > 7 && (link[:7] == "http://" || link[:8] == "https://")
}
