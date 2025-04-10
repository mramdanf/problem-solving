package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func fetchAsyncHeadlines(source string, wg *sync.WaitGroup, ch chan<- []string) {
	defer wg.Done()

	delay := time.Duration(rand.Intn(1000)+500) * time.Millisecond
	time.Sleep(delay)

	mockData := map[string][]string{
		"sourceA": {
			"headline A 1",
			"headline A 2",
		},
		"sourceB": {
			"headline B 1",
			"headline B 2",
		},
	}

	fmt.Printf("Fetched from %s\n", source)
	ch <- mockData[source]
}

func fetchSyncHeadlines(source string) []string {

	delay := time.Duration(rand.Intn(1000)+500) * time.Millisecond
	time.Sleep(delay)

	mockData := map[string][]string{
		"sourceA": {
			"headline A 1",
			"headline A 2",
		},
		"sourceB": {
			"headline B 1",
			"headline B 2",
		},
	}

	fmt.Printf("Fetched from %s\n", source)
	return mockData[source]
}

func main() {
	sources := []string{"sourceA", "sourceB"}
	start := time.Now()

	var wg sync.WaitGroup
	ch := make(chan []string, len(sources))

	for _, source := range sources {
		wg.Add(1)
		go fetchAsyncHeadlines(source, &wg, ch)
	}

	wg.Wait()
	close(ch)

	// uniqueHeadlines := make(map[string]struct{})
	// for _, source := range sources {
	// 	sourceHeadline := fetchSyncHeadlines(source)
	// 	for _, headline := range sourceHeadline {
	// 		uniqueHeadlines[headline] = struct{}{}
	// 	}
	// }

	uniqueHeadlines := make(map[string]struct{})
	for headlines := range ch {
		for _, headline := range headlines {
			uniqueHeadlines[headline] = struct{}{}
		}
	}

	fmt.Printf("\nCollected unique healines:\n")
	for headline := range uniqueHeadlines {
		fmt.Println(" -", headline)
	}

	duration := time.Since(start)
	fmt.Printf("\nTotal time take: %v", duration)
}
