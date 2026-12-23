// Command nara-scrape searches the OCR extracted text of every page of a
// National Archives catalog record for a name.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

const baseURL = "https://catalog.archives.gov/proxy/extractedText/"

type digitalObject struct {
	ObjectID      string  `json:"objectId"`
	ExtractedText *string `json:"extractedText"`
}

type extractedTextPage struct {
	Total          int             `json:"total"`
	DigitalObjects []digitalObject `json:"digitalObjects"`
}

type match struct {
	Page     int // 1-based objectPage in the catalog viewer
	ObjectID string
	Snippet  string
}

// findMatches returns objects whose text contains term (case-insensitive).
// firstPage is the 1-based page number of objs[0].
func findMatches(objs []digitalObject, term string, firstPage int) []match {
	needle := strings.ToLower(term)
	var out []match
	for i, o := range objs {
		if o.ExtractedText == nil {
			continue
		}
		idx := strings.Index(strings.ToLower(*o.ExtractedText), needle)
		if idx < 0 {
			continue
		}
		out = append(out, match{
			Page:     firstPage + i,
			ObjectID: o.ObjectID,
			Snippet:  snippet(*o.ExtractedText, idx, len(needle), 80),
		})
	}
	return out
}

// snippet returns text around [idx, idx+n) with up to ctx bytes on each side.
func snippet(text string, idx, n, ctx int) string {
	start := max(idx-ctx, 0)
	end := min(idx+n+ctx, len(text))
	return text[start:end]
}

func fetchPage(client *http.Client, naID string, page, limit int) (extractedTextPage, error) {
	url := fmt.Sprintf("%s%s?page=%d&limit=%d", baseURL, naID, page, limit)
	var lastErr error
	for attempt := range 4 {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * 2 * time.Second)
		}
		resp, err := client.Get(url)
		if err != nil {
			lastErr = err
			continue
		}
		var p extractedTextPage
		if resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("GET %s: %s", url, resp.Status)
			resp.Body.Close()
			continue
		}
		err = json.NewDecoder(resp.Body).Decode(&p)
		resp.Body.Close()
		if err != nil {
			lastErr = fmt.Errorf("decode %s: %w", url, err)
			continue
		}
		return p, nil
	}
	return extractedTextPage{}, lastErr
}

func main() {
	naID := flag.String("naid", "", "naId of the catalog record (one film), required")
	term := flag.String("term", "", "text to search for (case-insensitive), required")
	limit := flag.Int("limit", 100, "objects per API request")
	dump := flag.String("dump", "", "optional file to write all extracted text as JSON lines")
	flag.Parse()
	if *naID == "" || *term == "" {
		fmt.Fprintln(os.Stderr, "usage: nara-scrape -naid <naId of the film> -term <text> [-dump <file.jsonl>]")
		os.Exit(2)
	}

	client := &http.Client{Timeout: 60 * time.Second}

	var dumpEnc *json.Encoder
	if *dump != "" {
		f, err := os.Create(*dump)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer f.Close()
		dumpEnc = json.NewEncoder(f)
	}

	var matches []match
	total := -1
	for page := 1; total < 0 || (page-1)**limit < total; page++ {
		p, err := fetchPage(client, *naID, page, *limit)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		total = p.Total
		firstPage := (page-1)**limit + 1
		if dumpEnc != nil {
			for i, o := range p.DigitalObjects {
				if err := dumpEnc.Encode(map[string]any{"page": firstPage + i, "objectId": o.ObjectID, "text": o.ExtractedText}); err != nil {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(1)
				}
			}
		}
		matches = append(matches, findMatches(p.DigitalObjects, *term, firstPage)...)
		fmt.Fprintf(os.Stderr, "fetched %d/%d\n", min(page**limit, total), total)
		if len(p.DigitalObjects) == 0 {
			break
		}
	}

	fmt.Printf("%d page(s) contain %q\n", len(matches), *term)
	for _, m := range matches {
		fmt.Printf("\npage %d (objectId %s)\nhttps://catalog.archives.gov/id/%s?objectPage=%d&objectPanel=extracted\n%s\n",
			m.Page, m.ObjectID, *naID, m.Page, m.Snippet)
	}
}
