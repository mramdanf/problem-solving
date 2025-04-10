package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// Simulate fetching headlines from a news source
func fetchHeadlines(source string, wg *sync.WaitGroup, ch chan<- []string) {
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
	ch <- mockData[source]
}

func fetchHeadlinesSync(source string) []string {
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
	return mockData[source]
}

func getAsyncUniqueHeadlines(sources []string) map[string]struct{} {
	var wg sync.WaitGroup
	ch := make(chan []string, len(sources))

	for _, source := range sources {
		wg.Add(1)
		go fetchHeadlines(source, &wg, ch)
	}

	wg.Wait()
	close(ch)

	uniqueHeadlines := make(map[string]struct{})
	for headlines := range ch {
		for _, headline := range headlines {
			uniqueHeadlines[headline] = struct{}{}
		}
	}

	return uniqueHeadlines
}

func getSyncUniqueHeadlines(sources []string) map[string]struct{} {
	multiSourceHeadlines := make(map[string][]string)
	for _, source := range sources {
		sourceHeadline := fetchHeadlinesSync(source)
		multiSourceHeadlines[source] = sourceHeadline
	}

	uniqueHeadlines := make(map[string]struct{})
	for _, headlines := range multiSourceHeadlines {
		for _, headline := range headlines {
			uniqueHeadlines[headline] = struct{}{}
		}
	}
	return uniqueHeadlines
}

func main() {
	start := time.Now()

	sources := []string{"SourceA", "SourceB", "SourceC"}

	// uniqueHeadlines := getAsyncUniqueHeadlines(sources)
	uniqueHeadlines := getSyncUniqueHeadlines(sources)

	fmt.Println("\nCollected Unique Headlines:")
	for headline := range uniqueHeadlines {
		fmt.Println(" -", headline)
	}

	duration := time.Since(start)
	fmt.Printf("\nTotal Time Taken: %v\n", duration)
}
