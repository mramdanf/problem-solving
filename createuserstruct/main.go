package main

import (
	"errors"
	"fmt"
)

// Super-easy Go Question:

// > Create a `User` struct with `Name string` and `Age int`.
// >
// > Write a function:
// >
// > ```go
// > func birthday(user *User) error
// > ```
// >
// > Requirements:
// >
// > 1. If `user` is `nil`, return an error: `"user cannot be nil"`.
// > 2. Otherwise, increase `user.Age` by `1`.
// > 3. Return `nil` when successful.
// > 4. In `main`, call it for a valid user and print their new age.

// This practices:

// - Structs
// - Pointers: `*User` and changing the original `Age`
// - Error handling: returning and checking `error`

// Send your solution when ready.

type User struct {
	Name string
	Age  int
}

func birthday(user *User) error {
	if user == nil {
		return errors.New("user cannot be nil")
	}

	user.Age++
	return nil
}

func main() {
	// var user User
	err := birthday(nil)
	fmt.Println(err)
}
