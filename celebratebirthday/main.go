package main

import (
	"errors"
	"fmt"
)

// Do one short reinforcement exercise that combines all five parts:

// > Given `[]User`, find a user by name and increase their age by 1.
// >
// > ```go
// > func celebrateBirthday(users []User, name string) (*User, error)
// > ```
// >
// > Requirements:
// >
// > - Use a slice: `[]User`
// > - Use a map: count how many users were checked, such as `map[string]int{"checked": 2}`
// > - Return a pointer to the actual matching slice element: `&users[i]`
// > - Return `"user not found"` when missing
// > - Create a `Describer` interface with `Describe() string`, implemented by `User`
// > - Print the returned user's description

// If you complete this correctly and can explain why `&users[i]` is preferable to `&user`, Point 2 becomes ✅.

type User struct {
	Name string
	Age  int
}

type Describer interface {
	Describe() string
}

func (u User) Describe() string {
	return fmt.Sprintf("Happy birtday %s your age now %d", u.Name, u.Age)
}

func celebrateBirthday(users []User, name string) (*User, error) {
	stats := map[string]int{"checked": 0}
	for i := range users {
		stats["checked"]++
		if users[i].Name == name {
			users[i].Age++
			return &users[i], nil
		}
	}

	return nil, errors.New("user not found")
}

func main() {
	users := []User{
		{Name: "Budi", Age: 20},
		{Name: "Roni", Age: 17},
	}

	foundUser, err := celebrateBirthday(users, "Roni")
	if err != nil {
		fmt.Println(err)
		return
	}

	var describer Describer
	describer = foundUser

	fmt.Println(describer.Describe())
}
