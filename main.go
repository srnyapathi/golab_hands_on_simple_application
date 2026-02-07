package main

import "fmt"

func main() {
	var num1, num2 float64
	fmt.Print("Enter first number: ")
	fmt.Scan(&num1)
	fmt.Print("Enter second number: ")
	fmt.Scan(&num2)

	sum := num1 + num2
	product := num1 * num2
	difference := num1 - num2
	quotient := num1 / num2

	fmt.Printf("Sum: %.2f\n", sum)
	fmt.Printf("Product: %.2f\n", product)
	fmt.Printf("Difference: %.2f\n", difference)
	fmt.Printf("Quotient: %.2f\n", quotient)
}
