package gofakeit

import (
	"strings"
)

// silentHPrefixes start words whose h is not spoken, like an hour
var silentHPrefixes = []string{"heir", "honest", "honor", "honour", "hour"}

// consonantSoundPrefixes start words with a vowel that sounds like a consonant, like a union or a one
var consonantSoundPrefixes = []string{
	"eu", "once", "one", "unicorn", "uniform", "union", "unique", "unit", "univers", "us", "uten", "util",
}

// This will look at a few things to determine what kind of article to use for the word
func getArticle(word string) string {
	// If nothing is passed return empty
	if word == "" {
		return ""
	}

	word = strings.ToLower(word)

	// The article follows the sound of the word, so look for the exceptions to its first letter first
	for _, prefix := range silentHPrefixes {
		if strings.HasPrefix(word, prefix) {
			return "an"
		}
	}
	for _, prefix := range consonantSoundPrefixes {
		if strings.HasPrefix(word, prefix) {
			return "a"
		}
	}

	// If the word starts with a vowel, use an
	if strings.ContainsRune(vowels, rune(word[0])) {
		return "an"
	}

	return "a"
}
