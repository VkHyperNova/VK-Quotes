package main

import "github.com/abadojack/whatlanggo"

// detectLanguage guesses the language of a quote and returns its English name,
// for example "English" or "Estonian". It returns "" when it is not sure
// (very short text, numbers only, mixed languages), so the user types it instead.
func detectLanguage(text string) string {
	info := whatlanggo.Detect(text)
	if !info.IsReliable() {
		return ""
	}
	return info.Lang.String()
}
