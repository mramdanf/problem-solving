package main

import "fmt"

// Super-easy interface question:

// > Create an interface named `Describer` with this method:
// >
// > ```go
// > Describe() string
// > ```
// >
// > Create a `Book` struct with `Title string`.
// >
// > Make `Book` satisfy `Describer` by returning:
// >
// > ```text
// > Book: <title>
// > ```
// >
// > In `main`, store a `Book` inside a `Describer` variable and print `Describe()`.

// Expected output:

// ```text
// Book: Clean Code
// ```

type Describer interface {
	Describe() string
}

type Book struct {
	Title string
}

func (b Book) Describe() string {
	return "Book: " + b.Title
}

func main() {
	var describer Describer = Book{
		Title: "Clean Code",
	}
	fmt.Println(describer.Describe())

}
