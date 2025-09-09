package main

import "fmt"

func Counter() func() int {
	count := 0

	return func() int {
		count++
		return count
	}
}

func adder() func(int, int) int {
	return func(a, b int) int {
		return a + b
	}
}

func concat() func(string, string) string {
	return func(s1, s2 string) string {
		return s1 + " " + s2
	}
}

func main() {
	c1 := Counter()
	c2 := Counter()

	fmt.Println(c1())
	fmt.Println(c1())
	fmt.Println(c1())

	fmt.Println("Next Counter Start: ")
	fmt.Println(c2())
	fmt.Println(c2())

	fmt.Println("Sum of 2 number: ")
	SumAdd := adder()
	fmt.Println(SumAdd(2, 3))

	fmt.Println("Sum of 2 number: ")
	stringConcat := concat()
	fmt.Println(stringConcat("Hello", "GoLang"))
}
