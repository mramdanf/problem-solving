package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// Simulate fetching headlines from a news source
func fetchHeadlines(source string, wg *sync.WaitGroup, ch chan<- string) {
	defer wg.Done()

	// Simulate network latency
	delay := time.Duration(rand.Intn(1000)+500) * time.Millisecond
	time.Sleep(delay)

	mockData := map[string][]string{
		"SourceA": {
			"Go 1.22 Released",
			"New AI Tool Takes the Internet by Storm",
			"Economic Growth Predicted to Slow",
		},
		"SourceB": {
			"Breaking: Go 1.22 Released",
			"New Study Reveals Climate Trends",
			"Economic Growth Predicted to Slow",
		},
		"SourceC": {
			"Go 1.22 Released",
			"Global Markets See a Rise",
			"Tech Giants Launch New Initiative",
		},
	}

	fmt.Printf("Fetched from %s\n", source)
	for _, headline := range mockData[source] {
		ch <- headline
	}
}

func main() {
	start := time.Now()

	sources := []string{"SourceA", "SourceB", "SourceC"}
	var wg sync.WaitGroup
	ch := make(chan string)

	// Start concurrent fetching
	for _, source := range sources {
		wg.Add(1)
		go fetchHeadlines(source, &wg, ch)
	}

	// Close the channel once all producers are done, so consumption
	// below can start right away instead of waiting first
	go func() {
		wg.Wait()
		close(ch)
	}()

	// Deduplicate headlines as they arrive
	uniqueHeadlines := make(map[string]struct{})
	for headline := range ch {
		uniqueHeadlines[headline] = struct{}{}
	}

	fmt.Println("\nCollected Unique Headlines:")
	for headline := range uniqueHeadlines {
		fmt.Println(" -", headline)
	}

	duration := time.Since(start)
	fmt.Printf("\nTotal Time Taken: %v\n", duration)
}
