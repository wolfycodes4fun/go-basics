package main

import "fmt"

func main() {

	fmt.Println("Welcome to the Bank of GO 🏦")
	fmt.Println(`How may we help you?

1) Check balance
2) Deposity money
3) Withdraw money
4) Exit`)

	var choice int
	fmt.Print("Enter choice: ")
	fmt.Scan(&choice)
}
