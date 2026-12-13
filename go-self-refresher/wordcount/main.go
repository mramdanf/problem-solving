package main

import "fmt"
import "strings"

func main() {
	words := map[string]int{}
	sentences := "go is fun and go is fast"
	items := strings.Split(sentences, " ")
	
	for _, i := range items {
		words[i]++
	}
	fmt.Println(words["go"])
	val, ok := words["rust"]
	fmt.Println(val, ok)

}
