package main

import (
	"errors"
	"math"
)

func add(a, b float64) float64 {
	return a + b
}

func subtract(a, b float64) float64 {
	return a - b
}

func multiply(a, b float64) float64 {
	return a * b
}

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero is not allowed")
	}
	return a / b, nil
}

func power(base, exponent float64) (float64, error) {
	if base == 0 && exponent < 0 {
		return 0, errors.New("zero raised to a negative power is undefined")
	}
	return math.Pow(base, exponent), nil
}

func modulus(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("modulus by zero is not allowed")
	}
	return math.Mod(a, b), nil
}

func squareRoot(x float64) float64 {
	return math.Sqrt(x)
}

func average(numbers []float64) float64 {
	if len(numbers) == 0 {
		return 0
	}

	var sum float64
	for _, num := range numbers {
		sum += num
	}
	return sum / float64(len(numbers))
}
