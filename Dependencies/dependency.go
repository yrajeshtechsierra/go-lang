package main

import "fmt"

type Logger interface {
	Log(message string)
}

type ConsoleLogger struct{}

func (ConsoleLogger) Log(message string) {
	fmt.Println("[LOG]:", message)
}

type CalculatorService interface {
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

func Run(s CalculatorService, logger Logger, x, y int) {
	result := s.Calculate(x, y)
	logger.Log(fmt.Sprintf("Calculated result of %d and %d = %d", x, y, result))
}

func main() {
	logger := ConsoleLogger{}

	Run(AddService{}, logger, 10, 5) // 15
	Run(SubService{}, logger, 10, 5) // 5
	Run(MulService{}, logger, 10, 5) // 50
	Run(DivService{}, logger, 10, 5) // 2
}
