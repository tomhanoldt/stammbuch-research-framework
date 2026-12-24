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

// A video of Vimeo is known by "vimeo:" and its number, an unlisted one also by its key.
func TestVideoIDOfVimeo(t *testing.T) {
	for url, want := range map[string]string{
		"https://vimeo.com/123456789":                                         "vimeo:123456789",
		"https://www.vimeo.com/123456789?share=copy":                          "vimeo:123456789",
		"https://vimeo.com/channels/gedichte/123456789":                       "vimeo:123456789",
		"https://player.vimeo.com/video/123456789":                            "vimeo:123456789",
		"https://vimeo.com/123456789/ab12cd34ef":                              "vimeo:123456789:ab12cd34ef",
		"https://vimeo.com/123456789?h=ab12cd34ef":                            "vimeo:123456789:ab12cd34ef",
		"https://player.vimeo.com/video/123456789?badge=0&h=ab12cd34ef&dnt=1": "vimeo:123456789:ab12cd34ef",
	} {
		if got := videoID(url); got != want {
			t.Errorf("%s: id %q, want %q", url, got, want)
		}
	}
	for _, url := range []string{
		"http://vimeo.com/123456789", "https://vimeo.com/einname", "https://vimeo.com/user1234567", "https://vimeo.com/123", "https://vimeo.com/channels/gedichte",
		"https://vimeo.com/123456789/ab12cd34ef/more", "https://example.org/vimeo.com/123456789", "https://vimeo.com.example.org/123456789",
		"https://vimeo.com/123456789/<script>", "https://user@vimeo.com/123456789",
	} {
		if got := videoID(url); got != "" {
			t.Errorf("%s is no video, but id %q", url, got)
		}
	}
	if got := videoURL("vimeo:123456789"); got != "https://vimeo.com/123456789" {
		t.Errorf("address %q", got)
	}
	if got := videoURL("vimeo:123456789:ab12cd34ef"); got != "https://vimeo.com/123456789/ab12cd34ef" {
		t.Errorf("address of an unlisted video %q", got)
	}
}
