package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"

	"rendria.com/hello/countdown"
	"rendria.com/hello/dependency"
	"rendria.com/hello/fintech"
)

func main() {
	// Dependency()
	countdown.Countdown(os.Stdout,&countdown.DefaultSleeper{})
}

func Dependency() {
wallet := fintech.NewWallet(fintech.Bitcoin(1000))
	err := fintech.ProcessWithdrawal(wallet, "acc-123", fintech.Bitcoin(10000))

	if err != nil {
		if errors.Is(err,fintech.ErrInsufficientFunds) {
			fmt.Printf("The error %s, was actually wrapped in %s after all", err, ErrInsuffienctFunds)
		}
	}
	dependency.Greet(os.Stdout,"Chiagozie")

	log.Fatal(http.ListenAndServe(":5001", http.HandlerFunc(dependency.MyGreeterHandler)))
}
