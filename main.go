package main

import (
	"errors"
	"fmt"

	"rendria.com/hello/fintech"
)

func main() {
	wallet := fintech.NewWallet(fintech.Bitcoin(1000))
	err := fintech.ProcessWithdrawal(wallet, "acc-123", fintech.Bitcoin(10000))

	if err != nil {
		if errors.Is(err,fintech.ErrInsufficientFunds) {
			fmt.Printf("The error %s, was actually wrapped in %s after all", err, ErrInsuffienctFunds)
		}
	}
}
