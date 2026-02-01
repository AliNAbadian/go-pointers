package main

import (
	"fmt"
)

func main() {
	age := 30

	fmt.Println(age)

	var myage *int
	myage = &age

	*myage = 33
	fmt.Println(*myage)
	fmt.Println(age)

	doubledAge := doubleAge(&age)

	fmt.Println(doubledAge)
}

func doubleAge(number *int) int {
	return *number * 2
}
