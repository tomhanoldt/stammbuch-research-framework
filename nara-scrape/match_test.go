package main

import (
	"reflect"
	"testing"
)

func TestFindMatches(t *testing.T) {
	objs := []digitalObject{
		{ObjectID: "1", ExtractedText: nil},
		{ObjectID: "2", ExtractedText: strPtr("Vor- und Zuname MUSTERMANN\nKarl")},
		{ObjectID: "3", ExtractedText: strPtr("Beispiel, Otto")},
		{ObjectID: "4", ExtractedText: strPtr("Name: Mustermann Anna")},
	}
	got := findMatches(objs, "mustermann", 1)
	want := []match{
		{Page: 2, ObjectID: "2", Snippet: "Vor- und Zuname MUSTERMANN\nKarl"},
		{Page: 4, ObjectID: "4", Snippet: "Name: Mustermann Anna"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v want %+v", got, want)
	}
}

func TestFindMatchesOffset(t *testing.T) {
	objs := []digitalObject{{ObjectID: "9", ExtractedText: strPtr("mustermann")}}
	got := findMatches(objs, "Mustermann", 101)
	if len(got) != 1 || got[0].Page != 101 {
		t.Fatalf("got %+v", got)
	}
}

func TestSnippetTrimsLongText(t *testing.T) {
	text := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaMustermannbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	got := snippet(text, 80, len("Mustermann"), 20)
	want := "aaaaaaaaaaaaaaaaaaaaMustermannbbbbbbbbbbbbbbbbbbbb"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func strPtr(s string) *string { return &s }
