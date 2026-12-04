package main

import (
	"errors"
	"fmt"
	"os"
	"time"
)

const fileOfProfits = "profits.txt"

func main() {

	fmt.Print("Calculates your profits based on your income and more! 💰💰💰\n\n")
	var revenue, expenses, taxRate float64

	revenue = outputPrompt("Revenue: ")
	expenses = outputPrompt("Expenses: ")
	taxRate = outputPrompt("Tax rate(%): ")

	earningsBeforeTax, earningsAfterTax, ratio := calculateProfit(revenue, expenses, taxRate)

	// fmt.Println("Earnings before tax: ", earningsBeforeTax)
	// fmt.Println("Earnings after tax: ", earningsAfterTax)
	// fmt.Println("EBT / profit: ", earningsBeforeTax/earningsAfterTax)

	writeFinalRevenueDataToFile(earningsBeforeTax, earningsAfterTax, ratio)

	fmt.Println("-------------------------")
	fmt.Printf(`Earnings before tax: %.2f
Earnings after tax: %.2f
EBT/profit: %.1f
--------------------------`, earningsBeforeTax, earningsAfterTax, ratio)

	time.Sleep(100 * time.Second)
}

func outputPrompt(prompt string) (userInput float64) {
	fmt.Print(prompt)
	fmt.Scan(&userInput)

	// Program exits if invalid input is provided
	userInput, err := checkForNegativeValues(prompt, userInput)

	if err != nil {
		fmt.Println("ERROR: ", err)
		os.Exit(1)
	}

	return
}

func calculateProfit(revenue, expenses, taxRate float64) (EBT, EAT, ratio float64) {
	EBT = revenue - expenses
	EAT = EBT * (1 - taxRate/100)
	ratio = EBT / EAT

	return
}

func checkForNegativeValues(prompt string, userInput float64) (value float64, err error) {
	if userInput <= 0 {
		errorMessage := fmt.Sprintf("%v cannot be less than 0 \n", prompt)
		return userInput, errors.New(errorMessage)
	}
	return value, err
}

func writeFinalRevenueDataToFile(EBT, EAT, ratio float64) {
	content := fmt.Sprintf(`Revenue for year 2026-2027 🪙

--------------------------------
Earnings before tax: %.2f
Earnings after tax: %.2f
Ratio EBT/EAT: %.2f
--------------------------------`, EBT, EAT, ratio)

	os.WriteFile(fileOfProfits, []byte(content), 0644)
}
