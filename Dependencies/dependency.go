package main

import "fmt"

type CalculatorSercice interface {
	Calculate(a, b int) int
}

type AddService struct{}

func (AddService) Calculate(a, b int) int {
	return a + b
}

type SubService struct{}

func (SubService) Calculate(a, b int) int {
	return a - b
}

type MulService struct{}

func (MulService) Calculate(a, b int) int { return a * b }

// Divide service
type DivService struct{}

func (DivService) Calculate(a, b int) int {
	if b == 0 {
		fmt.Println("Error: divide by zero")
		return 0
	}
	return a / b
}

func Run(s CalculatorSercice, x, y int) {
	fmt.Println("Result: ", s.Calculate(x, y))
}

func main() {
	Run(AddService{}, 10, 5) // 15
	Run(SubService{}, 10, 5) // 5
	Run(MulService{}, 10, 5) // 50
	Run(DivService{}, 10, 5) // 2
}
