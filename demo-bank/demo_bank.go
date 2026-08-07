package main

import (
	"fmt"
	"os"
)

var accountBalance float64 = 1000

func main() {

	fmt.Println("Welcome to the Bank of GO 🏦")
	fmt.Println(`How may we help you?

1) Check balance
2) Deposit money
3) Withdraw money
4) Exit`)

	var choice int
	fmt.Print("Enter choice: ")
	fmt.Scan(&choice)

	if choice == 1 {
		fmt.Printf("Your balance is: %.2f", accountBalance)
	} else if choice == 2 {
		var depositAmount float64
		fmt.Print("How much would you like to deposit? ")
		fmt.Scan(&depositAmount)

		if !checkIfNegativeMonetaryValueIsPassed(depositAmount) {
			accountBalance += depositAmount
			fmt.Printf("Successfully deposited %.2f", depositAmount)
		}

	} else if choice == 3 {
		var withdrawalAmount float64
		fmt.Print("How much would you like to withdraw? ")
		fmt.Scan(&withdrawalAmount)

		if !checkIfNegativeMonetaryValueIsPassed(withdrawalAmount) && !checkIfWithdrawalGreaterThanBalance(withdrawalAmount) {
			accountBalance -= withdrawalAmount
			fmt.Printf("Successfuly withdrawn %.2f", withdrawalAmount)
		}

	} else {
		fmt.Println("Exiting application...")
		os.Exit(0)
	}
}

func checkIfNegativeMonetaryValueIsPassed(amount float64) (isNegative bool) {
	if amount < 0 {
		fmt.Println("You can't input negative cash dummy ☹️")
		return true
	}
	return false
}

func checkIfWithdrawalGreaterThanBalance(amount float64) (isGreater bool) {
	if amount > accountBalance {
		fmt.Println("You can't withdraw more than you have on your account dummy ☹️")
		return true
	}
	return false
}
