package main

import (
	"errors"
	"fmt"
)

type Account struct {
	successor *Account
	balance   int
}

func (a *Account) SetNext(account *Account) {
	a.successor = account
}

func (a *Account) Pay(amountToPay int) error {
	if a.canPay(amountToPay) {
		fmt.Printf("Successful payment ($%v) by %T account\n", amountToPay, a)
		return nil
	} else if a.successor != nil {
		fmt.Printf("Cannot pay by %T\n", a)
		return a.successor.Pay(amountToPay)

	}
	return errors.New("Non of accounts have enough balance")
}

func (a *Account) canPay(amount int) bool {
	return a.balance >= amount
}

type Bank struct {
	Account
}

func NewBank(balance int) *Bank {
	return &Bank{Account{balance: balance}}
}

type Paypal struct {
	Account
}

func NewPaypal(balance int) *Paypal {
	return &Paypal{Account{balance: balance}}
}

type Bitcoin struct {
	Account
}

func NewBitcoin(balance int) *Bitcoin {
	return &Bitcoin{Account{balance: balance}}
}

func main() {
	fmt.Println("Hello Chain Of Responsibility Pattern")

	bank := NewBank(100)
	paypal := NewPaypal(200)
	bitcoin := NewBitcoin(300)

	bank.SetNext(&paypal.Account)
	paypal.SetNext(&bitcoin.Account)

	err := bank.Pay(350)
	if err != nil {
		fmt.Println(err.Error())
	}

}
