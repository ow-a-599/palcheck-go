package main

import "testing"

func TestNormalize(t *testing.T) {
	cases := []struct{ in, want string }{
		{"A man, a plan, a canal: Panama", "amanaplanacanalpanama"},
		{"No lemon, no melon", "nolemonnomelon"},
		{"", ""},
		{"12321", "12321"},
		{"Café", "café"},
	}
	for _, tc := range cases {
		if got := normalize(tc.in); got != tc.want {
			t.Errorf("normalize(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestIsPalindrome(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"A man, a plan, a canal: Panama", true},
		{"palcheck", false},
		{"", true},
		{"Was it a car or a cat I saw?", true},
		{"No lemon, no melon", true},
		{"12321", true},
		{"12345", false},
	}
	for _, tc := range cases {
		if got := IsPalindrome(tc.in); got != tc.want {
			t.Errorf("IsPalindrome(%q) = %t, want %t", tc.in, got, tc.want)
		}
	}
}

func TestCheck(t *testing.T) {
	got := Check("A man, a plan, a canal: Panama")
	if !got.Palindrome {
		t.Fatalf("expected palindrome")
	}
	if got.Normalized != "amanaplanacanalpanama" {
		t.Fatalf("unexpected normalized value: %q", got.Normalized)
	}
	if got.Input != "A man, a plan, a canal: Panama" {
		t.Fatalf("input was not preserved")
	}
}

func TestCheckPunctuationOnly(t *testing.T) {
	got := Check("...")
	if got.Normalized != "" {
		t.Fatalf("normalized = %q, want empty", got.Normalized)
	}
	if !got.Palindrome {
		t.Fatalf("empty normalized text should be treated as a palindrome")
	}
}
