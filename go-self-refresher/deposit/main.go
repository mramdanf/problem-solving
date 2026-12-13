package main
import "fmt"

type Account struct {
	Balance int64
}

func (a Account) Deposit(add int64) {
	a.Balance+=add
}

func main(){ 
	account := Account{Balance: 100}
	account.Deposit(50)
	fmt.Println(account.Balance)


}








