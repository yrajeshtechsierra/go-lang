package main

import "fmt"

type Greeter interface {
	Greet(name string) string
}

type EnglishGreeter struct{}

func (EnglishGreeter) Greet(name string) string {
	return "Hello" + " " + name
}

type GreetHandler struct {
	greeter Greeter
}

func NewGreetHandler(g Greeter) *GreetHandler {
	return &GreetHandler{greeter: g}
}

func (h *GreetHandler) HandleGreeting(name string) {
	fmt.Println(h.greeter.Greet(name))
}
