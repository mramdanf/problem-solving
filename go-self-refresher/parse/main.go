package main

import (
	"fmt"
	"errors"
	"strconv"
	"strings"
)

func parseLine(line string) (string, int64, error) {
	chunks := strings.Split(line, ",")
	if len(chunks) != 2 {
		return "", 0, errors.New("invalid input")
	}
	amount, err := strconv.ParseInt(chunks[1], 10, 64)
	if err != nil {
		return "", 0, fmt.Errorf("error: %w", err)
	}

	return chunks[0], amount, nil
}

func main() {
	ins := []string{"ACC1,50000","ACC1,abc"}
	for _, inp := range ins {
		acc, amount, err := parseLine(inp)
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Println(acc, amount)
	}
}
