package main

import "fmt"

func add(a int, b int) int {
	return a + b
}

func subtract(a int, b int) int {
	return a - b
}

func multiply(a int, b int) int {
	return a * b
}

func system() {
	var firstNumber int
	var secondNumber int
	var operator string

	fmt.Println("Enter First Number... ")
	fmt.Scan(&firstNumber)

	fmt.Println("Enter Second Number... ")
	fmt.Scan(&secondNumber)

	fmt.Println("Enter Operator... ")
	fmt.Scan(&operator)

	switch operator {
	case "+":

		answer := add(firstNumber, secondNumber)
		fmt.Println(answer)

	case "-":

		answer := subtract(firstNumber, secondNumber)
		fmt.Println(answer)

	case "*":

		answer := multiply(firstNumber, secondNumber)
		fmt.Println(answer)

	}

}
