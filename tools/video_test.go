package main

import "testing"

// The same cases as the app knows (its Stammbaum\\Video and the theme's video.js): the tools and
// the app read an address alike.
func TestVideoID(t *testing.T) {
	const id = "aB3_dE-6gH9"
	for _, url := range []string{
		"https://www.youtube.com/watch?v=" + id,
		"https://youtube.com/watch?v=" + id,
		"https://m.youtube.com/watch?v=" + id + "&t=42s",
		"https://www.youtube.com/watch?feature=share&v=" + id,
		"https://youtu.be/" + id,
		"https://youtu.be/" + id + "?si=abc&t=10",
		"https://www.youtube.com/embed/" + id,
		"https://www.youtube-nocookie.com/embed/" + id + "?rel=0",
		"https://www.youtube.com/shorts/" + id,
		"https://www.youtube.com/live/" + id,
	} {
		if got := videoID(url); got != id {
			t.Errorf("%s: id %q", url, got)
		}
	}
	for _, url := range []string{
		"", "youtube", "http://www.youtube.com/watch?v=" + id, "https://www.youtube.com/watch?v=" + id + "x", "https://www.youtube.com/watch?v=short",
		"https://www.youtube.com/watch?list=" + id, "https://example.org/watch?v=" + id, "https://youtube.com.example.org/watch?v=" + id,
		"https://example.org/?u=https://youtu.be/" + id, "https://youtu.be/" + id + "/more", "https://www.youtube.com/channel/UCabcdefghijk",
		"https://user@youtu.be/" + id, "bilder/foto.jpg",
	} {
		if got := videoID(url); got != "" {
			t.Errorf("%s is no video, but id %q", url, got)
		}
	}
	if got := videoURL(id); got != "https://www.youtube.com/watch?v="+id {
		t.Errorf("address %q", got)
	}
}
