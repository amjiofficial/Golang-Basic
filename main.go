package main

import (
	"fmt"
	"math"
)

// Calculator functions
func Add(a, b float64) float64 {
	return a + b
}

func Subtract(a, b float64) float64 {
	return a - b
}

func Multiply(a, b float64) float64 {
	return a * b
}

func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("cannot divide by zero")
	}
	return a / b, nil
}

func Power(a, b float64) float64 {
	return math.Pow(a, b)
}

func SquareRoot(a float64) (float64, error) {
	if a < 0 {
		return 0, fmt.Errorf("cannot take square root of a negative number")
	}
	return math.Sqrt(a), nil
}

// Main menu
func main() {
	for {
		var choice int
		fmt.Println("\n=== Advanced Calculator ===")
		fmt.Println("1. Addition")
		fmt.Println("2. Subtraction")
		fmt.Println("3. Multiplication")
		fmt.Println("4. Division")
		fmt.Println("5. Power")
		fmt.Println("6. Square Root")
		fmt.Println("7. Exit")
		fmt.Print("Enter your choice: ")
		fmt.Scan(&choice)

		if choice == 7 {
			fmt.Println("Exiting Calculator. Goodbye!")
			break
		}

		var num1, num2 float64
		var result float64
		var err error

		switch choice {
		case 1:
			fmt.Print("Enter first number: ")
			fmt.Scan(&num1)
			fmt.Print("Enter second number: ")
			fmt.Scan(&num2)
			result = Add(num1, num2)
			fmt.Println("Result:", result)

		case 2:
			fmt.Print("Enter first number: ")
			fmt.Scan(&num1)
			fmt.Print("Enter second number: ")
			fmt.Scan(&num2)
			result = Subtract(num1, num2)
			fmt.Println("Result:", result)

		case 3:
			fmt.Print("Enter first number: ")
			fmt.Scan(&num1)
			fmt.Print("Enter second number: ")
			fmt.Scan(&num2)
			result = Multiply(num1, num2)
			fmt.Println("Result:", result)

		case 4:
			fmt.Print("Enter first number: ")
			fmt.Scan(&num1)
			fmt.Print("Enter second number: ")
			fmt.Scan(&num2)
			result, err = Divide(num1, num2)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Result:", result)
			}

		case 5:
			fmt.Print("Enter base number: ")
			fmt.Scan(&num1)
			fmt.Print("Enter exponent: ")
			fmt.Scan(&num2)
			result = Power(num1, num2)
			fmt.Println("Result:", result)

		case 6:
			fmt.Print("Enter number: ")
			fmt.Scan(&num1)
			result, err = SquareRoot(num1)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Result:", result)
			}

		default:
			fmt.Println("Invalid choice. Try again!")
		}
	}
}
