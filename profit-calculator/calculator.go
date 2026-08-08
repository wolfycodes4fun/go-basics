package main

import (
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
	checkForNegativeValues(prompt, userInput)

	return
}

func calculateProfit(revenue, expenses, taxRate float64) (EBT, EAT, ratio float64) {
	EBT = revenue - expenses
	EAT = EBT * (1 - taxRate/100)
	ratio = EBT / EAT

	return
}

func checkForNegativeValues(prompt string, value float64) {
	if value <= 0 {
		fmt.Printf("%v cannot be less than 0 \n", prompt)
		os.Exit(1)
	}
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
