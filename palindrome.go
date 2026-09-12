package main

import (
	"strings"
	"unicode"
)

// Result summarizes a palindrome check.
type Result struct {
	Input      string `json:"input"`
	Normalized string `json:"normalized"`
	Palindrome bool   `json:"palindrome"`
}

// normalize removes punctuation and whitespace, then folds letters to lower case.
func normalize(input string) string {
	var b strings.Builder
	b.Grow(len(input))
	for _, r := range input {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

// IsPalindrome reports whether input reads the same after normalization.
func IsPalindrome(input string) bool {
	return isPalindrome(normalize(input))
}

// Check returns the normalized text and palindrome decision.
func Check(input string) Result {
	normalized := normalize(input)
	return Result{
		Input:      input,
		Normalized: normalized,
		Palindrome: isPalindrome(normalized),
	}
}

func isPalindrome(s string) bool {
	runes := []rune(s)
	for left, right := 0, len(runes)-1; left < right; left, right = left+1, right-1 {
		if runes[left] != runes[right] {
			return false
		}
	}
	return true
}
