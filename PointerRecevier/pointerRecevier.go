package main

import "fmt"

// type Counter struct {
// 	count int
// }

// func (c Counter) IncrementByValue() {
// 	c.count++
// }

// func (c *Counter) IncrementByPointer() {
// 	c.count++
// }

// func main() {
// 	c2 := Counter{count: 10}
// 	c2.IncrementByPointer()
// 	fmt.Println("After IncrementByPointer:", c2.count)
// }

// Car Example

type Car struct {
	speed int
}

func (c Car) Accelerate() {
	c.speed += 10
}

func (c Car) Brake() {
	if c.speed >= 10 {
		c.speed -= 10
	}
}

// func main() {
// 	car := Car{}
// 	car.Accelerate()
// 	car.Accelerate()
// 	car.Brake()
// 	fmt.Println("Car Speed:", car.speed)
// }

// Invertary Example:-

type Inventory struct {
	stock int
}

func (i *Inventory) AddStock(n int) {
	i.stock += n
}

func (i *Inventory) Sell(n int) {
	if n > i.stock {
		fmt.Println("Not enough stock")
		return
	}
	i.stock -= n
}

func main() {
	item := Inventory{stock: 10}
	item.AddStock(5)
	item.Sell(3)
	fmt.Println("Stock left:", item.stock) // 12
}
