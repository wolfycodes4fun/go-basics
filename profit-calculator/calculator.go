package main

import (
	"fmt"
	"time"
)

func main() {

	fmt.Println("Calculates your profits based on your income and more! 💰💰💰")
	var revenue, expenses, taxRate float64

	fmt.Print("Enter your revenue: ")
	fmt.Scan(&revenue)

	fmt.Print("Enter your expenses: ")
	fmt.Scan(&expenses)

	fmt.Print("Enter tax rate(%) 🥲: ")
	fmt.Scan(&taxRate)

	earningsBeforeTax := revenue - expenses
	earningsAfterTax := earningsBeforeTax * (1 - taxRate/100)

	// fmt.Println("Earnings before tax: ", earningsBeforeTax)
	// fmt.Println("Earnings after tax: ", earningsAfterTax)
	// fmt.Println("EBT / profit: ", earningsBeforeTax/earningsAfterTax)

	fmt.Printf(`Earnings before tax: %.2f
Earnings after tax: %.2f
EBT/profit: %.1f`, earningsBeforeTax, earningsAfterTax, earningsBeforeTax/earningsAfterTax)

	time.Sleep(100 * time.Second)
}
