package main

import "fmt"

// Next super-easy Go question: slices and maps.

// > Given a slice of names, return a map showing how many times each name appears.
// >
// > Example:
// >
// > ```go
// > names := []string{"Ana", "Budi", "Ana", "Cici"}
// > ```
// >
// > Expected result:
// >
// > ```go
// > map[string]int{
// > 	"Ana":  2,
// > 	"Budi": 1,
// > 	"Cici": 1,
// > }
// > ```

// Write this function:

// ```go
// func countNames(names []string) map[string]int
// ```

// Then call it in `main` and print the result.

// After this, we will do one tiny interface question.

func countNames(names []string) map[string]int {
	namesMap := make(map[string]int)
	for _, name := range names {
		namesMap[name]++
	}
	return namesMap
}

func main() {
	result := countNames([]string{"Ana", "Budi", "Ana", "Cici"})
	fmt.Println(result)
}
