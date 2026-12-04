package main

import (
	"fmt"
	"math"
	"time"
)

const inflationRate = 1.4

func main() {

	var investmentAmount, interestRate, years float64

	fmt.Println("A not-so-fancy investment calculator for your daily needs 💵")

	fmt.Print("Enter investment amount: ")
	fmt.Scan(&investmentAmount)

	fmt.Print("Enter interest rate: ")
	fmt.Scan(&interestRate)

	fmt.Print("Enter how long (in years) you will keep your money invested: ")
	fmt.Scan(&years)

	futureValue, futureRealValue := calculateFutureValues(investmentAmount, interestRate, years)

	formattedFV := fmt.Sprintf("Future value of investment: %.2f \n", futureValue)
	formattedFRV := fmt.Sprintf("Future value after taking inflation into account: %.2f", futureRealValue)

	// fmt.Println("Future Value of Investment: ", futureValue)
	// fmt.Println("Future value after taking inflation into account: ", futureRealValue)
	fmt.Print(formattedFV)
	fmt.Print(formattedFRV)

	time.Sleep(100 * time.Second)
}

// The return variables can be defined in the function signature, in that case we can simply type the return statement
func calculateFutureValues(investmentAmount, interestRate, years float64) (fv, rfv float64) {

	fv = investmentAmount * math.Pow(1+interestRate/100, years)
	rfv = fv / math.Pow(1+inflationRate/100, years)

	// return fv, rfv
	return
}
