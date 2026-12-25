package views

import (
	"strings"
	"unicode/utf8"
)

// A CoverColor is a color a book's cover can have. Books store the Key, so
// keep existing keys when changing this list.
type CoverColor struct {
	Key        string
	Name       string
	background string
	text       string
}

// CoverColors is ordered along the spectrum. New books take the color after
// the one added last, which turns the shelf into a gradient.
var CoverColors = []CoverColor{
	{"violet", "Violet", "bg-cover-violet", "text-white"},
	{"ultramarine", "Ultramarine", "bg-cover-ultramarine", "text-white"},
	{"azure", "Azure", "bg-cover-azure", "text-white"},
	{"petrol", "Petrol", "bg-cover-petrol", "text-white"},
	{"green", "Green", "bg-cover-green", "text-white"},
	{"apple", "Apple", "bg-cover-apple", "text-cover-ink"},
	{"yellow", "Yellow", "bg-cover-yellow", "text-cover-ink"},
	{"marigold", "Marigold", "bg-cover-marigold", "text-cover-ink"},
	{"orange", "Orange", "bg-cover-orange", "text-cover-ink"},
	{"red", "Red", "bg-cover-red", "text-white"},
	{"raspberry", "Raspberry", "bg-cover-raspberry", "text-white"},
	{"plum", "Plum", "bg-cover-plum", "text-white"},
}

// FindCoverColor returns the color with the given key.
func FindCoverColor(key string) (CoverColor, bool) {
	for _, c := range CoverColors {
		if c.Key == key {
			return c, true
		}
	}
	return CoverColor{}, false
}

// NextCoverColor returns the color that follows key on the spectrum, and the
// first one if there is no such key.
func NextCoverColor(key string) CoverColor {
	for i, c := range CoverColors {
		if c.Key == key {
			return CoverColors[(i+1)%len(CoverColors)]
		}
	}
	return CoverColors[0]
}

func coverClass(key string) string {
	c, ok := FindCoverColor(key)
	if !ok {
		c = CoverColors[0]
	}
	return c.background + " " + c.text
}

// titleSizeClass picks a size at which the title fits on the cover, looking at
// its length and at its longest word. Sizes are relative to the cover's width.
func titleSizeClass(title string) string {
	longestWord := 0
	for _, word := range strings.Fields(title) {
		longestWord = max(longestWord, utf8.RuneCountInString(word))
	}
	length := utf8.RuneCountInString(title)

	switch {
	case length <= 24 && longestWord <= 9:
		return "text-[17cqw]"
	case length <= 50 && longestWord <= 12:
		return "text-[13cqw]"
	case length <= 90 && longestWord <= 16:
		return "text-[10cqw]"
	default:
		return "text-[8cqw]"
	}
}
