package main

import "fmt"

// closure
func Operate(a, b int, fn func(int, int) int) int {
	return fn(a, b)
}

// closure
func MultiplierNumber(num1 int) func(...int) int {
	return func(nums ...int) int {
		if len(nums) == 0 {
			return num1 * 1
		}
		return num1 * nums[0]
	}
}

type Calculator struct {
	result int
	op     func(int, int) int
}

func NewCalculator(start int, op func(int, int) int) *Calculator {
	return &Calculator{result: start, op: op}
}

func (c *Calculator) Apply(nums ...int) int {
	for _, n := range nums {
		c.result = c.op(c.result, n)
	}
	return c.result
}

func main() {
	sum := Operate(5, 3, func(i1, i2 int) int { return i1 * i2 })
	fmt.Println(sum)

	multiNumber := MultiplierNumber(2)
	fmt.Println(multiNumber(5))

	addCalc := NewCalculator(10, func(a, b int) int { return a * b })
	fmt.Println(addCalc.Apply(8))
}
