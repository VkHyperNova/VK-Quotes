package main

import "testing"

func TestDetectLanguage(t *testing.T) {
	tests := []struct {
		name, text, want string
	}{
		{"english", "The only thing we have to fear is fear itself, and nothing else matters", "English"},
		{"estonian", "Inimene on see, mida ta teeb, mitte see, mida ta ütleb, et ta teeb", "Estonian"},
		{"russian", "Человек есть то, что он делает, а не то, что он говорит", "Russian"},
		{"empty", "", ""},
		{"numbers only", "12345 67890", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := detectLanguage(tt.text); got != tt.want {
				t.Errorf("detectLanguage(%q) = %q, want %q", tt.text, got, tt.want)
			}
		})
	}
}

func TestPromptEntry_LanguageSuggestion(t *testing.T) {
	t.Run("new quote: language is pre-filled from the text", func(t *testing.T) {
		q := testQuotes()
		calls := fakePrompt(t,
			"The only thing we have to fear is fear itself, and nothing else matters",
			"Someone", enter, enter, "n")

		got, err := q.promptEntry(Quote{}, true)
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

		got, err := q.promptEntry(Quote{}, true)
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

		if _, err := q.promptEntry(existing, false); err != nil {
			t.Fatal(err)
		}
		if (*calls)[2].suggestion != "Estonian" {
			t.Errorf("suggestion = %q, want the old Estonian", (*calls)[2].suggestion)
		}
	})
}
