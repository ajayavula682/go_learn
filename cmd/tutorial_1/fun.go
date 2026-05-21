package main

import (
	"errors"
	"fmt"
)

func main() {
	var printValue string = "Hello from main function"
	printMe(printValue)

	var numerator int = 10
	var denominator int = 2

	divisionResult, remainder, err := intDiv(numerator, denominator)

	if err != nil {
		fmt.Println(err.Error())
	} else if remainder == 0 {
		fmt.Printf("result %v with no remainder\n", divisionResult)
	} else {
		fmt.Printf("result %v with remainder %v\n", divisionResult, remainder)
	}

	if 1 == 1 && 2 == 2 {
		fmt.Println("This condition is always true")
	}

	if 1 == 1 || 2 == 2 {
		fmt.Println("This condition is always true")
	}
}

func printMe(value string) {
	fmt.Println(value)
}

func intDiv(numerator int, denominator int) (int, int, error) {
	if denominator == 0 {
		return 0, 0, errors.New("denominator cannot be zero")
	}

	result := numerator / denominator
	remainder := numerator % denominator
	return result, remainder, nil
}
