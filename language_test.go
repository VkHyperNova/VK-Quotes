package main

import "testing"

func TestDetectLanguage(t *testing.T) {
	tests := []struct {
		text string
		want string
	}{
		{"The only thing we have to fear is fear itself.", "English"},
		{"To be or not to be", "English"},
		{"Be yourself; everyone else is already taken.", "English"},
		{"Inimene on kõigi asjade mõõt.", "Estonian"},
		{"Mida sa teed, seda sa saad", "Estonian"},
		{"Kes ei riski, see ei joo šampanjat.", "Estonian"},
		{"Человек есть мера всех вещей.", "Russian"},
		{"Что посеешь, то и пожнёшь", "Russian"},
		{"Привет, как дела?", "Russian"},
		{"", ""},
		{"!!! 123", ""},
	}
	for _, tc := range tests {
		got := detectLanguage(tc.text)
		if got != tc.want {
			t.Errorf("detectLanguage(%q) = %q, want %q", tc.text, got, tc.want)
		}
	}
}

func TestPromptEntry_LanguageSuggestion(t *testing.T) {
	t.Run("new quote: language is pre-filled from the text", func(t *testing.T) {
		q := testQuotes()
		calls := fakePrompt(t,
			"The only thing we have to fear is fear itself, and nothing else matters",
			"Someone", enter, enter, "n")

		got, err := q.promptQuoteEntry(Quote{}, true)
		if err != nil {
			t.Fatal(err)
		}
		if (*calls)[2].suggestion != "English" {
			t.Errorf("language suggestion = %q, want English", (*calls)[2].suggestion)
		}
		if got.LANGUAGE != "English" {
			t.Errorf("Enter should accept the suggestion, got %q", got.LANGUAGE)
		}
	})

	t.Run("the user can overwrite the guess", func(t *testing.T) {
		q := testQuotes()
		fakePrompt(t,
			"The only thing we have to fear is fear itself, and nothing else matters",
			"Someone", "Estonian", enter, "n")

		got, err := q.promptQuoteEntry(Quote{}, true)
		if err != nil {
			t.Fatal(err)
		}
		if got.LANGUAGE != "Estonian" {
			t.Errorf("got %q, want the typed Estonian", got.LANGUAGE)
		}
	})

	t.Run("an existing language is kept, not re-detected", func(t *testing.T) {
		q := testQuotes()
		existing := Quote{ID: 9, QUOTE: "The only thing we have to fear is fear itself, and nothing else matters",
			AUTHOR: "A", LANGUAGE: "Estonian"}
		calls := fakePrompt(t, enter, enter, enter, enter, enter)

		if _, err := q.promptQuoteEntry(existing, false); err != nil {
			t.Fatal(err)
		}
		if (*calls)[2].suggestion != "Estonian" {
			t.Errorf("suggestion = %q, want the old Estonian", (*calls)[2].suggestion)
		}
	})
}
