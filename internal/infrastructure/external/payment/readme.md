# PAYMENT

The payment is using strategy design pattern.

### Key Features
- Payment Processor Interface: Standard interface for different payment processors.

- Multiple Payment Providers: Supports Stripe and 2C2P.

### PaymentProcessor Interface
The PaymentProcessor interface has the following method:

```go
type PaymentProcessor interface {
    ProcessPayment(amount float64, currency string) (string, error)
}
```

Each payment processor (Stripe, 2C2P) implements this interface.

### Set Processor
```go
package payment

import (
	"fmt"
)

// PaymentProcessor interface that all payment providers must implement
type PaymentProcessor interface {
	ProcessPayment(amount float64, currency string) (string, error)
}

// PaymentContext holds the reference to the current payment processor strategy
type PaymentContext struct {
	processor PaymentProcessor
}

// NewPaymentContext creates a new PaymentContext with a given processor strategy
func NewPaymentContext(processor PaymentProcessor) *PaymentContext {
	return &PaymentContext{processor: processor}
}

// SetProcessor allows switching to a different payment processor at runtime
func (pc *PaymentContext) SetProcessor(processor PaymentProcessor) {
	pc.processor = processor
}

// ProcessPayment delegates the payment processing to the currently set processor
func (pc *PaymentContext) ProcessPayment(amount float64, currency string) (string, error) {
	if pc.processor == nil {
		return "", fmt.Errorf("no payment processor set")
	}
	return pc.processor.ProcessPayment(amount, currency)
}
```

### Stripe Processor
```go
package payment

import (
	"github.com/stripe/stripe-go"
	"github.com/stripe/stripe-go/paymentintent"
)

// StripeProcessor implements the PaymentProcessor interface for Stripe
type StripeProcessor struct {
	SecretKey string
}

// ProcessPayment processes payment using Stripe's Payment Intent API
func (s *StripeProcessor) ProcessPayment(amount float64, currency string) (string, error) {
	stripe.Key = s.SecretKey
	params := &stripe.PaymentIntentParams{
		Amount:   stripe.Int64(int64(amount * 100)), // Amount in cents
		Currency: stripe.String(currency),
	}
	pi, err := paymentintent.New(params)
	if err != nil {
		return "", fmt.Errorf("failed to create payment intent: %v", err)
	}
	return pi.ID, nil
}

```

### Using PaymentContext to Process Payments
```go
package main

import (
	"fmt"
	"log"
	"payment" // Replace with the correct import path
)

func main() {
	// Create instances of the payment processors
	stripeProcessor := &payment.StripeProcessor{SecretKey: "your-stripe-secret-key"}
	twoC2PProcessor := &payment.TwoC2PProcessor{APIKey: "your-2c2p-api-key"}

	// Create a new PaymentContext and set the Stripe processor
	context := payment.NewPaymentContext(stripeProcessor)

	// Process a payment using Stripe
	paymentID, err := context.ProcessPayment(100.0, "usd")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Stripe Payment ID: %s\n", paymentID)

	// Switch to the 2C2P processor
	context.SetProcessor(twoC2PProcessor)

	// Process a payment using 2C2P
	paymentID, err = context.ProcessPayment(100.0, "usd")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("2C2P Payment ID: %s\n", paymentID)
}

```