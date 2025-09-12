package main

import "fmt"

// 1. Write a function to calculate the area of a circle. (Take something, return something)

func AreaOfCircle(radius int) float64 {
	return 3.14 * float64(radius*radius)
}

// 2. Write a function to calculate the factorial of a number. (Take something, return something)
func Factorial(num int) int {
	if num == 0 {
		return 1
	} else {
		return Factorial(num-1) * num
	}
}

// 3. Write a function isPrime() to check if a number is prime or not. Function should take an integer as an argument and should return true if the number is prime, otherwise return false.

func IsPrime(num int) bool {
	if num <= 1 {
		return false
	}
	for i := 2; i*i <= num; i++ {
		if num%i == 0 {
			return false
		}
	}
	return true
}

// 4. Write a function to calculate the LCM of two numbers. (Take something, return something)
func LCM(num1, num2 int) int {
	x, y := num1, num2

	for y != 0 {
		x, y = y, x%y
	}

	gcd := x
	return (num1 * num2) / gcd

}

// 5. Write a recursive function to calculate the sum of N natural numbers. (Take something, return something)
func NaturalNumber(num int) int {
	total := 0

	for i := 0; i <= num; i++ {
		total += i
	}

	return total
}

// 6. Write a function to find the greatest among three numbers. (Take something, return something)
func GreatestNumber(num1, num2, num3 int) int {
	if num1 > num2 {
		return num1
	} else if num2 > num3 {
		return num2
	} else {
		return num3
	}
}

func main() {

	/*
		var radius float64
		fmt.Print("Enter a number: ")
		fmt.Scanln(&radius)

		area := AreaOfCircle(int(radius))
		fmt.Printf("Area of circle: %.2f\n", area)
	*/
	// fmt.Println(Factorial(3))

	// fmt.Println(IsPrime(11))

	// fmt.Println(LCM(4, 5))
	// fmt.Println(NaturalNumber(10))
	// fmt.Println(GreatestNumber(10, 99, 9))

	// language := []string{"reactjs", "javascript", "swift", "python", "ruby", "goLang"}
	// var index int = 2
	// language = append(language[:index], language[index+1:]...)
	// fmt.Println(language)

	language := make(map[string]string)
	language["JS"] = "Javasript"
	language["RB"] = "Ruby"
	language["PY"] = "Python"

	fmt.Println(language)
}
