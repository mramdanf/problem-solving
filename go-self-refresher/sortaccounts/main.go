package main

import (
	"fmt"
	"sort"
)

type Account struct {
	ID      string
	Balance int64
}

func main() {
	accounts := []Account{
		{ID: "A", Balance: 300},
		{ID: "B", Balance: 900},
		{ID: "C", Balance: 100},
	}
	sort.Slice(accounts, func(i, j int) bool {
		return accounts[i].Balance > accounts[j].Balance
	})
	for _, a := range accounts {
		fmt.Printf("%s %d\n", a.ID, a.Balance)
	}
}
