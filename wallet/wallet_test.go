package wallet

import (
	"fmt"
	"testing"
)

func TestWallet(t *testing.T) {

	wallet := Wallet{}

	wallet.Deposit(Bitcon(10))

	got := wallet.Balance()
	want:= Bitcon(10)

	fmt.Printf("address of balance in wallet is %p \n",&wallet.balance)

	if got != want {
		t.Errorf("got %2.f, want %2.f", got, want)
	}

}