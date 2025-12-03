package main

import (
	"fmt"
	"os"
)

func main() {
	var choice int
	var num1, num2 float64
	var numbers []float64
	var err error

	fmt.Println("")
	fmt.Println("    ADVANCED CLI CALCULATOR")
	fmt.Println("")

	for {
		printMenu()
		fmt.Print("Enter your choice (1-10): ")

		for {
			_, err = fmt.Scan(&choice)
			if err != nil {
				fmt.Println("Invalid input! Please enter a number (1-10).")
				fmt.Print("Enter your choice (1-10): ")
				var discard string
				fmt.Scanln(&discard)
				continue
			}
			if choice < 1 || choice > 10 {
				fmt.Println("Invalid choice! Please enter a number between 1 and 10.")
				fmt.Print("Enter your choice (1-10): ")
				continue
			}
			break
		}

		switch choice {
		case 1, 2, 3, 4, 5, 6:
			num1, num2 = getTwoNumbers()
			if err != nil {
				continue
			}

			var result float64
			var operation string

			switch choice {
			case 1:
				result = add(num1, num2)
				operation = "+"
			case 2:
				result = subtract(num1, num2)
				operation = "-"
			case 3:
				result = multiply(num1, num2)
				operation = "*"
			case 4:
				result, err = divide(num1, num2)
				if err != nil {
					fmt.Printf("Error: %v\n", err)
					continue
				}
				operation = "/"
			case 5:
				result, err = power(num1, num2)
				if err != nil {
					fmt.Printf("Error: %v\n", err)
					continue
				}
				operation = "^"
			case 6:
				result, err = modulus(num1, num2)
				if err != nil {
					fmt.Printf("Error: %v\n", err)
					continue
				}
				operation = "%"
			}

			fmt.Printf("%s %s %s = %s\n",
				formatNum(num1), operation, formatNum(num2), formatNum(result))
			AddToHistory(fmt.Sprintf("%s %s %s = %s",
				formatNum(num1), operation, formatNum(num2), formatNum(result)))

		case 7:
			num1 = getSingleNumber("Enter a number: ")
			if num1 < 0 {
				fmt.Println("Error: Cannot calculate square root of a negative number!")
				continue
			}
			result := squareRoot(num1)
			fmt.Printf("√%s = %s\n", formatNum(num1), formatNum(result))
			AddToHistory(fmt.Sprintf("√%s = %s", formatNum(num1), formatNum(result)))

		case 8:
			numbers = getMultipleNumbers()
			if len(numbers) == 0 {
				fmt.Println("No numbers entered!")
				continue
			}
			result := average(numbers)
			fmt.Printf("Average of %d numbers = %s\n", len(numbers), formatNum(result))
			AddToHistory(fmt.Sprintf("Average of %d numbers = %s", len(numbers), formatNum(result)))

		case 9:
			ShowHistory()

		case 10:
			fmt.Println("Thank you for using the Advanced CLI Calculator!")
			fmt.Println("Goodbye!")
			os.Exit(0)
		}

		fmt.Println()
	}
}

func formatNum(n float64) string {
	s := fmt.Sprintf("%v", n)
	for i := 0; i < len(s); i++ {
		if s[i] == '.' {
			j := len(s) - 1
			for j > i && s[j] == '0' {
				j--
			}
			if s[j] == '.' {
				return s[:j]
			}
			return s[:j+1]
		}
	}
	return s
}

func printMenu() {
	fmt.Println("\nMenu:")
	fmt.Println("1. Add (+)")
	fmt.Println("2. Subtract (-)")
	fmt.Println("3. Multiply (*)")
	fmt.Println("4. Divide (/)")
	fmt.Println("5. Power (^)")
	fmt.Println("6. Modulus (%)")
	fmt.Println("7. Square Root (√)")
	fmt.Println("8. Average")
	fmt.Println("9. Show History")
	fmt.Println("10. Exit")
}

func getTwoNumbers() (float64, float64) {
	var num1, num2 float64
	var err error

	for {
		fmt.Print("Enter first number: ")
		_, err = fmt.Scan(&num1)
		if err != nil {
			fmt.Println("Invalid input! Please enter a valid number.")
			var discard string
			fmt.Scanln(&discard)
			continue
		}
		break
	}

	for {
		fmt.Print("Enter second number: ")
		_, err = fmt.Scan(&num2)
		if err != nil {
			fmt.Println("Invalid input! Please enter a valid number.")
			var discard string
			fmt.Scanln(&discard)
			continue
		}
		break
	}

	return num1, num2
}

func getSingleNumber(prompt string) float64 {
	var num float64
	var err error

	for {
		fmt.Print(prompt)
		_, err = fmt.Scan(&num)
		if err != nil {
			fmt.Println("Invalid input! Please enter a valid number.")
			var discard string
			fmt.Scanln(&discard)
			continue
		}
		break
	}

	return num
}

func getMultipleNumbers() []float64 {
	var count int
	var err error

	for {
		fmt.Print("How many numbers do you want to average? ")
		_, err = fmt.Scan(&count)
		if err != nil || count <= 0 {
			fmt.Println("Invalid input! Please enter a positive integer.")
			var discard string
			fmt.Scanln(&discard)
			continue
		}
		break
	}

	numbers := make([]float64, count)

	for i := 0; i < count; i++ {
		for {
			fmt.Printf("Enter number %d: ", i+1)
			_, err = fmt.Scan(&numbers[i])
			if err != nil {
				fmt.Println("Invalid input! Please enter a valid number.")
				var discard string
				fmt.Scanln(&discard)
				continue
			}
			break
		}
	}

	return numbers
}
