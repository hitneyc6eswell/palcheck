package main

import (
	"errors"
	"strings"
	"unicode"
)

var ErrNoLettersOrDigits = errors.New("candidate has no letters or digits")

// Result describes one palindrome candidate.
type Result struct {
	Input      string `json:"input"`
	Normalized string `json:"normalized"`
	Palindrome bool   `json:"palindrome"`
}

// NormalizeCandidate keeps letters and digits and lowercases letters.
func NormalizeCandidate(input string) string {
	var builder strings.Builder
	for _, r := range input {
		switch {
		case unicode.IsLetter(r):
			builder.WriteRune(unicode.ToLower(r))
		case unicode.IsDigit(r):
			builder.WriteRune(r)
		}
	}
	return builder.String()
}

// IsPalindrome reports whether input reads the same after normalization.
func IsPalindrome(input string) bool {
	normalized := NormalizeCandidate(input)
	if normalized == "" {
		return false
	}
	return isPalindromeNormalized(normalized)
}

// Check returns a structured result or an error for an empty candidate.
func Check(input string) (Result, error) {
	normalized := NormalizeCandidate(input)
	if normalized == "" {
		return Result{Input: input}, ErrNoLettersOrDigits
	}
	return Result{
		Input:      input,
		Normalized: normalized,
		Palindrome: isPalindromeNormalized(normalized),
	}, nil
}

func isPalindromeNormalized(input string) bool {
	runes := []rune(input)
	for left, right := 0, len(runes)-1; left < right; left, right = left+1, right-1 {
		if runes[left] != runes[right] {
			return false
		}
	}
	return true
}
