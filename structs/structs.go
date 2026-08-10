package main

import (
	"example/intro-to-structs/utils"
	"fmt"
)

func main() {
	firstName := utils.GetUserData("Please enter your first name: ")
	lastName := utils.GetUserData("Please enter your last name: ")
	dateOfBirth := utils.GetUserData("Please enter your birthdate (MM/DD/YYYY): ")

	fmt.Println(firstName, lastName, dateOfBirth)
}
