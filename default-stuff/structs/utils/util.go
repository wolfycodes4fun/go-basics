package utils

import "fmt"

func GetUserData(prompt string) (value string) {
	fmt.Print(prompt)
	fmt.Scan(&value)

	return
}
