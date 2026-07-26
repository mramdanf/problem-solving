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
	categoryMap := make(map[string]*string)

	for _, log := range logs {
		parts := strings.Split(log, ", ")

		status := strings.ToUpper(parts[3])
		if status != "COMPLETED" {
			continue
		}

		category := parts[1]
		if categoryMap[category] == nil {
			emptyString := ""
			categoryMap[category] = &emptyString
		}

		categoryMap[category] = &log
	}

	categories := make([]string, 0, len(categoryMap))
	for c, _ := range categoryMap {
		categories = append(categories, c)
	}
	return categories
}

func main() {
	orderLogs := []string{
		"ord101, Electronics, 299.99, COMPLETED",
		"ord102, Clothing, 45.50, COMPLETED",
		"ord103, Electronics, 15.99, COMPLETED",
		"ord104, Home, 120.00, CANCELLED",
		"ord105, Books, 9.99, COMPLETED",
		"ord106, Clothing, 89.99, COMPLETED",
	}

	uniqueCategories := analyze_orders(orderLogs)

	for _, cat := range uniqueCategories {
		fmt.Println(cat)
	}
}
