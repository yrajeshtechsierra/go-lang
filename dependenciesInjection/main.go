package main

func main() {
	// greeter := EnglishGreeter{}
	// handler := NewGreetHandler(greeter)

	// handler.HandleGreeting("Charlie")
	// handler.HandleGreeting("World")

	// mongolServices := NewUserService(MongoRepo{})
	// mongolServices.Register("Alice")

	// mysqlServices := NewUserService(MySQLRepo{})
	// mysqlServices.Register("Alice")

	// paypalCheckout := NewCheckoutService(PayPal{})
	// paypalCheckout.Checkout(99.99)

	// payTmCheckout := NewCheckoutService(PayTm{})
	// payTmCheckout.Checkout(10.00)

	// phonePeCheckout := NewCheckoutService(PhonePe{})
	// phonePeCheckout.Checkout(80.00)

	// googlePeCheckout := NewCheckoutService(GooglePe{})
	// googlePeCheckout.Checkout(70.00)

	NewAlertService(EmailNotifier{}).SendAlert("Server Down!")
	NewAlertService(SMSNotifier{}).SendAlert("Low Balance!")
	NewAlertService(PushNotifier{}).SendAlert("New Login Detected!")
}
