package main

import "fmt"

func main() {
	// Number of array
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8}

	// Map Functions
	var squares []int
	for _, v := range numbers {
		squares = append(squares, v*v)
	}
	fmt.Println("Squares:", squares)

	// Filter Function
	var evens []int
	for _, v := range numbers {
		if v%2 == 0 {
			evens = append(evens, v)
		}
	}
	fmt.Println("Evens:", evens)

	// Reduce Function
	sum := 0
	for _, v := range numbers {
		sum += v
	}
	fmt.Println("Sum of numbers :", sum)
}
