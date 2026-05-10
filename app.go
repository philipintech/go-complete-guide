package main

import "fmt"

func main() {
	fmt.Print("Print me!")
	age := 36
	agePointer := &age
	fmt.Print("Age is:", *agePointer, "\n")

}
