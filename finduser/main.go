package main

import (
	"errors"
	"fmt"
)

// Super-easy combined Go question:

// > Write a function that finds a user by name.
// >
// > ```go
// > type User struct {
// > 	Name string
// > 	Age  int
// > }
// >
// > func findUser(users []User, name string) (*User, error)
// > ```
// >
// > Requirements:

// 1. Loop through the `users` slice.
// 2. If a user's `Name` matches `name`, return a pointer to that user and `nil`.
// 3. If no user matches, return `nil` and an error: `"user not found"`.
// 4. In `main`, search for `"Budi"` and print their age.

// Use this data:

// ```go
// users := []User{
// 	{Name: "Ana", Age: 20},
// 	{Name: "Budi", Age: 25},
// }
// ```

// Expected output:

// ```text
// 25
// ```

type User struct {
	Name string
	Age  int
}

func findUser(users []User, name string) (*User, error) {
	for i := range users {
		if users[i].Name == name {
			return &users[i], nil
		}
	}
	return nil, errors.New("user not found")
}

func main() {
	users := []User{
		{Name: "Ana", Age: 20},
		{Name: "Budi", Age: 25},
	}

	foundUser, err := findUser(users, "Budi")
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(foundUser.Age)
}
