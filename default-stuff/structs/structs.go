package main

import (
	"example/intro-to-structs/utils"
	"fmt"
	"time"
)

type user struct {
	firstName   string
	lastName    string
	dateOfBirth string
	createdAt   time.Time
}

func (u user) outputUserDetails() {
	fmt.Printf("First Name: %v \n Last Name: %v \n Date of Birth: %v", u.firstName, u.lastName, u.dateOfBirth)
}

// Pass a pointer to mutate the fields of a struct
func (u *user) clearUserName() {
	u.firstName = ""
	u.lastName = ""
}

func main() {
	firstName := utils.GetUserData("Please enter your first name: ")
	lastName := utils.GetUserData("Please enter your last name: ")
	dateOfBirth := utils.GetUserData("Please enter your birthdate (MM/DD/YYYY): ")

	var appUser user = user{firstName, lastName, dateOfBirth, time.Now()}

	appUser.outputUserDetails()
}
