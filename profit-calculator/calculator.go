package main

import (
	"fmt"
	"time"
)

func main() {

	fmt.Println("Calculates your profits based on your income and more! 💰💰💰")
	var revenue, expenses, taxRate float64

	revenue = outputPrompt("Enter your revenue: ")
	expenses = outputPrompt("Enter your expenses: ")
	taxRate = outputPrompt("Enter tax rate(%) 🥲: ")

	earningsBeforeTax, earningsAfterTax, ratio := calculateProfit(revenue, expenses, taxRate)

	// fmt.Println("Earnings before tax: ", earningsBeforeTax)
	// fmt.Println("Earnings after tax: ", earningsAfterTax)
	// fmt.Println("EBT / profit: ", earningsBeforeTax/earningsAfterTax)

	fmt.Printf(`Earnings before tax: %.2f
Earnings after tax: %.2f
EBT/profit: %.1f`, earningsBeforeTax, earningsAfterTax, ratio)

	time.Sleep(100 * time.Second)
}

func outputPrompt(prompt string) (userInput float64) {
	fmt.Print(prompt)
	fmt.Scan(&userInput)

	return
}

func calculateProfit(revenue, expenses, taxRate float64) (EBT, EAT, ratio float64) {
	EBT = revenue - expenses
	EAT = EBT * (1 - taxRate/100)
	ratio = EBT / EAT

	return
}
