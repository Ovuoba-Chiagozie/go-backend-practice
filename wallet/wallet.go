package wallet

import "fmt"

type Bitcon float64

type Wallet struct {
	balance Bitcon
}

func (w *Wallet) Balance() Bitcon {
	return w.balance
}

func (w *Wallet) Deposit(amount Bitcon) {

	fmt.Printf("adress of balance in Deposit is %p \n",&w.balance)
	w.balance += amount
}
