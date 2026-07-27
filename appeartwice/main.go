package main

import "fmt"

// Luna workers are unavailable in this session, so I’ll coach you directly.

// Week 1, super-easy Question 1:

// > Given an array of integers, return `true` if any number appears at least twice. Otherwise return `false`.
// >
// > Example: `[1, 2, 3, 1]` returns `true`.

// Please answer like an interview:

// 1. Clarify assumptions.
// 2. Brute-force approach.
// 3. Better approach.
// 4. Compilable Go code.
// 5. Time and space complexity.
// 6. Two edge cases.

// Send your answer and I’ll review it gently, then give the next easy question.

func check_twice(nums []int) bool {
	stats := make(map[int]int)

	for _, num := range nums {
		stats[num]++
		if stats[num] >= 2 {
			return true
		}
	}
	return false
}

func main() {
	res := check_twice([]int{1, 2, 3, 4})
	fmt.Println(res)
}
