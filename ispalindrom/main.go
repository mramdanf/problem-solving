package main

import "fmt"

// Luna skill loaded, but this runtime does not expose the `luna` worker model. I’ll continue directly unless you want me to use Terra instead.

// Super-easy Question 2:

// > Given a string `s`, return `true` if it is a palindrome, otherwise return `false`.
// >
// > A palindrome reads the same forward and backward.
// >
// > Examples:
// > - `"level"` → `true`
// > - `"hello"` → `false`
// > - `""` → `true`

// Use two pointers: one at the start, one at the end. Send your Go solution with time and space complexity.

func isPalindrom(s string) bool {
	left := 0
	right := len(s) - 1
	for left < right {
		if s[left] != s[right] {
			return false
		}
		left++
		right--
	}
	return true
}

func main() {
	fmt.Println(isPalindrom("level"))
	fmt.Println(isPalindrom("supri"))
}
