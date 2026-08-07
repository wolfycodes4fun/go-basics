package main

import (
	"fmt"
	"os"
)

var accountBalance float64 = 1000

func main() {

	fmt.Println("Welcome to the Bank of GO 🏦")

	for {
		fmt.Println(`How may we help you?

1) Check balance
2) Deposit money
3) Withdraw money
4) Exit`)

		var choice int
		fmt.Print("Enter choice: ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			fmt.Printf("Your balance is: %.2f \n", accountBalance)
		case 2:
			var depositAmount float64
			fmt.Print("How much would you like to deposit? ")
			fmt.Scan(&depositAmount)

			if checkIfNegativeMonetaryValueIsPassed(depositAmount) {
				continue
			}
			accountBalance += depositAmount
			fmt.Printf("Successfully deposited %.2f \n", depositAmount)
			writeBalanceToTextFile(accountBalance)
		case 3:
			var withdrawalAmount float64
			fmt.Print("How much would you like to withdraw? ")
			fmt.Scan(&withdrawalAmount)

			if checkIfNegativeMonetaryValueIsPassed(withdrawalAmount) || checkIfWithdrawalGreaterThanBalance(withdrawalAmount) {
				continue
			}
			accountBalance -= withdrawalAmount
			fmt.Printf("Successfuly withdrawn %.2f \n", withdrawalAmount)
			writeBalanceToTextFile(accountBalance)
		default:
			fmt.Println("Thanks for choosing to bank with us! Exiting application...")
			os.Exit(0)
		}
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

func writeBalanceToTextFile(balance float64) {
	balanceAsText := fmt.Sprint("Account balance: ", accountBalance)
	os.WriteFile("balance.txt", []byte(balanceAsText), 0644)
}
