package basics

import "fmt"

// Topic 1: variables, control flow, functions, defer/panic/recover, iota.
// Fill in each TODO. Run `go test ./...` from go-refresher/ to check yourself.

// Grade returns "A" for score>=90, "B" for >=80, "C" for >=70, otherwise "F".
func Grade(score int) string {
	// TODO: implement using switch (no fallthrough needed)
	switch {
	case score >= 90:
		return "A"
	case score >= 80:
		return "B"
	case score >= 70:
		return "C"
	}
	return "F"
}

// SumAll returns the sum of all given ints. Should work with zero args too.
func SumAll(nums ...int) int {
	// TODO: implement using a variadic parameter
	acc := 0
	for _, n := range nums {
		acc += n
	}
	return acc
}

// DivMod returns the quotient and remainder of a/b using named return values.
func DivMod(a, b int) (q, r int) {
	// TODO: assign q and r directly (named returns), then a bare `return`
	q = a / b
	r = a % b
	return
}

// SafeDivide returns a/b, but if b is 0 it must not panic or crash the
// program — instead it recovers and returns err != nil.
// Hint: divide-by-zero on ints panics; use defer + recover.
func SafeDivide(a, b int) (result int, err error) {
	// TODO: implement using defer/recover
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("safe divide: %v", r)
		}
	}()
	result = a / b
	return result, nil
}

// Weekday is an enum built with iota.
type Weekday int

const (
	Sunday Weekday = iota
	Monday
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
)

// IsWeekend reports whether d is Saturday or Sunday.
func IsWeekend(d Weekday) bool {
	// TODO: implement
	if d == Saturday || d == Sunday {
		return true
	}
	return false
}
