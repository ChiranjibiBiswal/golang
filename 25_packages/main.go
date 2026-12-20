package main

import (
	"fmt"
	"packages/auth"
	"packages/user"

	"github.com/fatih/color"
)

func main() {
	auth.LoginDetails("AdminUser", 123456)

	session := auth.GetSession()

	fmt.Println("session:", session)

	user := user.User{
		Email: "adminmail123@gmail.com",
		Phone: "7654321890",
	}
	// fmt.Println(user.Email, user.Phone)

	color.Red(user.Email)
	color.Blue(user.Phone)
}
