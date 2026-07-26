package main

import (
	"fmt"
	"strings"
)

/*
 You are analyzing an e-commerce order log to find unique categories.
 The log format is: <Order ID>, <Category>, <Price>, <Status>

 For example:
 ord101, Electronics, 299.99, COMPLETED
 ord102, Clothing, 45.50, COMPLETED
 ord103, Electronics, 15.99, COMPLETED
 ord104, Home, 120.00, CANCELLED
 ord105, Books, 9.99, COMPLETED
 ord106, Clothing, 89.99, COMPLETED

 Write a function analyze_orders that accepts a slice of log lines and returns
 a slice of unique categories that have at least one COMPLETED order, in the
 exact order they first appeared in the logs.

 Expected output for the sample above:
 Electronics
 Clothing
 Books
*/

func analyze_orders(logs []string) []string {
	categories := make(map[string]bool)

	for _, log := range logs {
		parts := strings.Split(log, ", ")
		if len(parts) < 4 {
			continue
		}

		status := strings.TrimSpace(parts[3])
		if status != "COMPLETED" {
			continue
		}

		category := strings.TrimSpace(parts[1])
		categories[category] = true
	}

	result := make([]string, 0, len(categories))
	for cat := range categories {
		result = append(result, cat)
	}

	return result
}

func main() {
	logs := []string{
		"ord101, Electronics, 299.99, COMPLETED",
		"ord102, Clothing, 45.50, COMPLETED",
		"ord103, Electronics, 15.99, COMPLETED",
		"ord104, Home, 120.00, CANCELLED",
		"ord105, Books, 9.99, COMPLETED",
		"ord106, Clothing, 89.99, COMPLETED",
	}

	for _, cat := range analyze_orders(logs) {
		fmt.Println(cat)
	}
}
