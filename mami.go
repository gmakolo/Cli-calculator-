package main

import "fmt"

func main() {
    var num1, num2 float64
    var operation string

	fmt.Println("Welcome to Gift Calculator ")
    fmt.Print("Enter first number: ")
    _, err := fmt.Scan(&num1)
    if err != nil {
        fmt.Println("Error, you must use a number!")
        return
    }
    
    
    fmt.Print("Enter second number: ")
    _, err = fmt.Scan(&num2)
    if err != nil {
        fmt.Println("Error, you must use  number!")
        return
    }
    
   
    fmt.Print("Enter operation (+, -, *, /): ")
    fmt.Scan(&operation)
    
    
    switch operation {
    case "+":
        fmt.Printf("Result: %g\n", num1+num2)
    case "-":
        fmt.Printf("Result: %g\n", num1-num2)
    case "*":
        fmt.Printf("Result: %g\n", num1*num2)
    case "/":
        if num2 == 0 {
            fmt.Println("Error: Division by zero!")
            return
        }
        fmt.Printf("Result: %g\n", num1/num2)
    default:
        fmt.Println("Invalid operation! Use +, -, *, or /")
    }	
}	