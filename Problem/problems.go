package main

import (
	"fmt"
	"strings"
)

// FOR LOOP => only construct in go for looping
// func main() {
// 	// for i := 0; i < 3; i++ {
// 	// 	fmt.Println(i)
// 	// }

// 	// for i := range 5 {
// 	// 	fmt.Println(i)
// 	// }

// 	arr := []int{1, 3, 4, 5, 6, 7, 77, 9, 8}
// 	for i := 0; i < len(arr); i++ {
// 		if arr[i]%2 != 0 {
// 			fmt.Println("Number is even: ", arr[i])
// 		}
// 	}
// }

// Q1. Write a Go program to print the first 10 natural numbers.
func NaturalNumner() {
	for i := 1; i <= 10; i++ {
		fmt.Println(i)
	}
}

// Q2. Write a Go program to print the first 10 even numbers.
func EvenNumber() {
	for i := 2; i <= 10; i++ {
		if i%2 == 0 {
			fmt.Println(i)
		}
	}
}

// Q3. Write a Go program to print the first 10 odd numbers.
func OddNumber() {
	for i := 2; i <= 10; i++ {
		if i%2 != 0 {
			fmt.Println(i)
		}
	}
}

// Q4. Write a Go program to print the first 10 even numbers in reverse order.
func ReverseEvenNumber() {
	for i := 10; i >= 2; i-- {
		if i%2 == 0 {
			fmt.Println(i)
		}
	}
}

// Q5. Write a Go program to print the multiplication table of a number accepted from the user.
func MultiplicationTable(num int) {
	for i := 1; i <= 10; i++ {
		fmt.Printf("%d X %d = %d\n", num, i, num*i)
	}
}

// Q6. Write a Go program to find the factorial of a number.
func Factorial(num int) int {
	if num == 0 {
		return 1
	}
	return num * Factorial(num-1)
}

// Q7. Write a Go program to print all prime numbers between 1 and 50.
func PrimeNumber() {
	for i := 2; i <= 50; i++ {
		isPrime := true
		for j := 2; j*j <= i; j++ {
			if i%j == 0 {
				isPrime = false
				break
			}
		}

		if isPrime {
			fmt.Println(i)
		}
	}
}

// Q8. Write a Go program to print the following pattern:
// 5 5 5 5 5
// 4 4 4 4
// 3 3 3
// 2 2
// 1

func StarRevesePattern(num int) string {
	str := ""
	for i := 1; i <= num; i++ {
		for j := 0; j <= num-i; j++ {
			str += fmt.Sprintf("%d", i)
		}
		str += "\n"
	}
	fmt.Println(str)
	return str
}

// func PrimeNumber() {
// 	for i := 2; i <= 50; i++ {
// 		isPrime := true
// 		for j := 2; j*j <= i; j++ { // start from 2
// 			if i%j == 0 {
// 				isPrime = false
// 				break
// 			}
// 		}
// 		if isPrime {
// 			fmt.Println(i)
// 		}
// 	}
// }

// Q9. Write a Go program to print the following pattern:
// *
// **
// ***
// ****

func StarPattern(num int) string {
	output := ""
	for i := 1; i <= num; i++ {
		for j := 1; j <= i; j++ {
			output += "*"
		}
		output += "\n"
	}
	fmt.Println(output)
	return output
}

// Q10. Write a Go program to accept a number and check whether it is a palindrome or not.
func PalindromeNumber(str string) {
	reverseString := ""

	for i := len(str) - 1; i >= 0; i-- {
		reverseString += string(str[i])
	}

	// if strings.ToLower(reverseString) == strings.ToLower(str) {
	if strings.EqualFold(reverseString, str) {
		fmt.Println("The give string is palindrome: ", str)
	} else {
		fmt.Println("The give string is not palindrome: ", str)
	}
}

// Q11. Write a Go program to accept a number from the user and calculate the sum of all numbers from 1 to that number.
func SumOfNumber(num int) int {
	output := 0
	for i := 1; i <= num; i++ {
		output += i
	}
	fmt.Println(output)
	return output
}

// Q18. Write a Go program to display the Fibonacci series up to 10 terms.
func FibonacciSeries(num int) int {
	switch num {
	case 0:
		return 0
	case 1:
		return 1
	default:
		return FibonacciSeries(num-1) + FibonacciSeries(num-2)
	}
}

// Q15. Write a Go program to iterate over a list and display numbers divisible by 5. If a number greater than 150 is found, stop the loop.
// list := []int{12, 15, 32, 42, 55, 75, 122, 132, 150, 180, 200}

func DisplayDivisibleNumber() {
	list := []int{12, 15, 32, 42, 55, 75, 122, 132, 150, 180, 200}
	for _, num := range list {
		if num%5 == 0 {
			fmt.Println(num)
		}
	}
}

// Q16. Write a Go program to reverse a given integer number.
// (Example: input = 76542, output = 24567)

func ReveseInteger() {
	input := 76542
	reverseNumber := 0

	for input > 0 {
		digit := input % 10
		reverseNumber = reverseNumber*10 + digit
		input /= 10
	}
	fmt.Println(reverseNumber)
}

func main() {

	// Dynamic Number from the user
	// var num int
	// fmt.Println("Enter a number: ")
	// fmt.Scan(&num)

	// NaturalNumner()
	// EvenNumber()
	// OddNumber()
	// ReverseEvenNumber()
	// MultiplicationTable(8)
	// fmt.Println(Factorial(num))
	// PrimeNumber()
	// StarRevesePattern(num)
	// StarPattern(5)
	// PalindromeNumber("Hello")
	// SumOfNumber(2)
	// fmt.Println(FibonacciSeries(num))
	// DisplayDivisibleNumber()
	ReveseInteger()
}
