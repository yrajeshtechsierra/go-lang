package main

import "fmt"

type PaymentGateway interface {
	Pay(amount float64) string
}

// PayPal Users
type PayPal struct{}

func (PayPal) Pay(amount float64) string {
	return fmt.Sprintf("Paid $%.2f using PayPal", amount)
}

// PayTm Users
type PayTm struct{}

func (PayTm) Pay(amount float64) string {
	return fmt.Sprintf("Paid $%.2f using PayTm", amount)
}

// PhonePe Users
type PhonePe struct{}

func (PhonePe) Pay(amount float64) string {
	return fmt.Sprintf("Paid $%.2f using PhonePe", amount)
}

// PhonePe Users
type GooglePe struct{}

func (GooglePe) Pay(amount float64) string {
	return fmt.Sprintf("Paid $%.2f using GooglePe", amount)
}

type CheckoutService struct {
	gateway PaymentGateway
}

func NewCheckoutService(g PaymentGateway) *CheckoutService {
	return &CheckoutService{gateway: g}
}

func (c *CheckoutService) Checkout(amount float64) {
	fmt.Println(c.gateway.Pay(amount))
}
