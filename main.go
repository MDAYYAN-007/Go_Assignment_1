package main

import (
	"fmt"
	"learnpackage/compoundinterest"
	"learnpackage/simpleinterest"
)

type User struct {
	Name string
	Age  int
}

func (u User) ChangeNameByValue(newName string) {
	u.Name = newName
}

func (u *User) ChangeNameByPointer(newName string) {
	u.Name = newName
}

func main() {
	fmt.Println(simpleinterest.Calculate(1000, 5, 2))

	fmt.Println()

	fmt.Println(compoundinterest.CalculateCompoundInterest(1000, 5, 4, 2))

	user := User{Name: "Alice", Age: 25}

	user.ChangeNameByValue("Bob")
	fmt.Println("After value method:", user.Name)

	user.ChangeNameByPointer("Charlie")
	fmt.Println("After pointer method:", user.Name)
}
