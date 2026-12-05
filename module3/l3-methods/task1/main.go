package main

import "fmt"

type Account struct {
	Owner   string
	Balance int
}

func (a Account) GetBalance() int {
	return a.Balance
}

func (a *Account) Deposit(amount int) bool {
	if a == nil || amount <= 0 {
		return false
	}
	a.Balance += amount
	return true
}

func (a *Account) Withdraw(amount int) bool {
	if a == nil || amount <= 0 {
		return false
	}
	if amount > a.Balance {
		return false
	}
	a.Balance -= amount
	return true
}

func main() {
	thomas := Account{Owner: "Thomas", Balance: 100}
	fmt.Println(thomas.GetBalance())
	fmt.Println(thomas.Deposit(10), thomas.GetBalance())
	fmt.Println(thomas.Withdraw(50), thomas.GetBalance())
	fmt.Println(thomas.Withdraw(65), thomas.GetBalance())
	fmt.Println(thomas.Deposit(0), thomas.GetBalance())
	fmt.Println(thomas.Withdraw(0), thomas.GetBalance())
	fmt.Println(thomas.Withdraw(60), thomas.GetBalance())
	fmt.Println(thomas.Deposit(-50), thomas.GetBalance())
	fmt.Println(thomas.Withdraw(-67), thomas.GetBalance())
	var bob *Account
	fmt.Println(bob.Deposit(10))
	fmt.Println(bob.Withdraw(10))
	martin := thomas
	fmt.Println(thomas.GetBalance())
	fmt.Println(martin.GetBalance())
	martin.Deposit(500)
	fmt.Println(thomas.GetBalance())
	fmt.Println(martin.GetBalance())

}
