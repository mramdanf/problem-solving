package main

import "fmt"

func main() {
	n := 3
	for n > 0 {
		fmt.Printf("%d ", n)
		n--
	}
	fmt.Println()

	statuses := []string{"SUCCESS", "FAILED", "PENDING"}
	for _, s := range statuses {
		sw := statusWord(s)
		fmt.Printf("%s ", sw)
	}
	fmt.Println()
}

func statusWord(status string) string {
	switch status {
	case "SUCCESS":
		return "ok"
	case "FAILED":
		return "retry?"
	}
	return "wait"
}
