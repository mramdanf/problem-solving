package main

import (
	"fmt"
	"errors"
)
var ErrInsufficient = errors.New("insufficient balance")


func withdraw(balance, amt int64) (int64, error) {
	if amt > balance {
		return balance, fmt.Errorf("withdraw %d from %d: %w", amt, balance, ErrInsufficient)
	}
	return balance - amt, nil
}

func main() {
	newBalance, err := withdraw(100,200)
	if err != nil {
		fmt.Println(err, errors.Is(err, ErrInsufficient))
	} else {
		fmt.Println(newBalance, err)
	}
}
