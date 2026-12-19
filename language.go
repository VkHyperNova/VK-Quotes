package main

import (
	"strings"
	"unicode"

	"github.com/pemistahl/lingua-go"
)

// The detector is expensive to build (it loads language models), so it is
// built once and reused. It is safe for concurrent use.
//
// It only ever returns English, Estonian or Russian (or "" when unsure).
var detector = lingua.NewLanguageDetectorBuilder().
	FromLanguages(
		lingua.English,
		lingua.Estonian,
		lingua.Russian,
	).
	WithMinimumRelativeDistance(0.1).
	Build()

// detectLanguage guesses the language of a quote and returns its English name,
// for example "English" or "Estonian". It returns "" when it is not sure,
// so the user can enter it instead.
func detectLanguage(text string) string {
	text = strings.TrimSpace(text)

	letters := 0
	for _, r := range text {
		if unicode.IsLetter(r) {
			letters++
		}
	}
	if letters < 2 {
		return ""
	}

	language, ok := detector.DetectLanguageOf(text)
	if !ok {
		return ""
	}
	return language.String()
}
