package main

import "fmt"

type Notifier interface {
	Notify(msg string)
}

type EmailNotifier struct{}

func (EmailNotifier) Notify(msg string) {
	fmt.Println("📧 Email:", msg)
}

type SMSNotifier struct{}

func (SMSNotifier) Notify(msg string) { fmt.Println("📱 SMS:", msg) }

type PushNotifier struct{}

func (PushNotifier) Notify(msg string) { fmt.Println("🔔 Push:", msg) }

type AlertService struct {
	notifier Notifier
}

func NewAlertService(n Notifier) *AlertService {
	return &AlertService{notifier: n}
}

func (a *AlertService) SendAlert(msg string) {
	a.notifier.Notify(msg)
}
