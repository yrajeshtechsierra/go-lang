package main

import "fmt"

type Rectangle struct {
	width, height float64
}

func (r Rectangle) Area() float64 {
	return r.width * r.height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.width + r.height)
}

func main() {
	rect := Rectangle{width: 10, height: 5}

	fmt.Println("Area:", rect.Area())
	fmt.Println("Perimeter:", rect.Perimeter())
}

// Employess

type Employee struct {
	name   string
	salary float64
}

func (e *Employee) GiveRaise(amount float64) {
	e.salary += amount
}

func (e Employee) Info() {
	fmt.Printf("Employee: %s, Salary: %.2f\n", e.name, e.salary)
}

// func main() {
// 	emp := Employee{name: "Vishal", salary: 50000}
// 	emp.Info()
// 	emp.GiveRaise(5000)
// 	emp.Info()
// }
