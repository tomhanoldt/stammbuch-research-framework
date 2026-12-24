package main

import "testing"

func TestRenderMarkdown(t *testing.T) {
	md := "Erste Zeile mit *kursiv* und **fett**,\nzweite Zeile <b>.\n\n## Ein Abschnitt\n\n> „Zitat“\n> weiter\n\n![Bild & Text.](bilder/a.jpg)\n\n#Kein Titel\n"
	want := "<p>Erste Zeile mit <em>kursiv</em> und <strong>fett</strong>,\nzweite Zeile &lt;b&gt;.</p>\n" +
		"<h2>Ein Abschnitt</h2>\n" +
		"<blockquote><p>„Zitat“\nweiter</p></blockquote>\n" +
		`<figure><img src="bilder/a.jpg" alt="Bild &amp; Text."><figcaption>Bild &amp; Text.</figcaption></figure>` + "\n" +
		"<p>#Kein Titel</p>\n"
	if got := renderMarkdown(md); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// A video of YouTube stands in a text as a picture does; the app plays it in place, a booklet
// prints its name and address.
func TestRenderMarkdownWithAVideo(t *testing.T) {
	md := "Davor.\n\n![Oma erzählt vom *Umzug* & mehr.](https://youtu.be/aB3_dE-6gH9?t=10)\n\nDanach.\n"
	want := "<p>Davor.</p>\n" +
		`<figure><a class="video" href="https://www.youtube.com/watch?v=aB3_dE-6gH9">Oma erzählt vom <em>Umzug</em> &amp; mehr.</a></figure>` + "\n" +
		"<p>Danach.</p>\n"
	if got := renderMarkdown(md); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestRenderMarkdownWithAVideoOfVimeo(t *testing.T) {
	want := `<figure><a class="video" href="https://vimeo.com/123456789/ab12cd34ef">Ein Gedicht, gelesen 1999.</a></figure>` + "\n"
	if got := renderMarkdown("![Ein Gedicht, gelesen 1999.](https://vimeo.com/123456789?h=ab12cd34ef)\n"); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
