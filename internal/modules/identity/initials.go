package identity

import (
	"strings"
	"unicode"
)

// Initials are what a client draws in a person's or group's circle: the first
// letter of the first and of the last word. A letter keeps its marks, so that a
// Devanagari syllable stays whole.
func Initials(name, fallback string) string {
	if strings.TrimSpace(name) == "" {
		name = fallback
	}
	words := strings.FieldsFunc(name, func(letter rune) bool { return unicode.IsSpace(letter) || letter == '.' || letter == '_' })
	switch len(words) {
	case 0:
		return "?"
	case 1:
		return firstLetter(words[0])
	}
	return firstLetter(words[0]) + firstLetter(words[len(words)-1])
}

func firstLetter(word string) string {
	letter := []rune{}
	for _, next := range word {
		if len(letter) > 0 && !unicode.IsMark(next) {
			break
		}
		letter = append(letter, next)
	}
	return strings.ToUpper(string(letter))
}
