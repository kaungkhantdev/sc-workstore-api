package payment

import (
	"fmt"
)

type WebhookResult struct {
	EventType            string
	TransactionID        string
	PaymentStatus        string
	PaymentMethod        string
	Currency             string
	PaymentTransactionID string
	AdditionalInfo       map[string]interface{}
}

type PaymentContext struct {
	processor PaymentProcessor
}

func NewPaymentContext(processor PaymentProcessor) *PaymentContext {
	return &PaymentContext{processor: processor}
}

func (pc *PaymentContext) ProcessPayment(amount float64, currency string, paymentTransactionID int) (string, error) {
	if pc.processor == nil {
		return "", fmt.Errorf("no payment processor set")
	}
	return pc.processor.ProcessPayment(amount, currency, paymentTransactionID)
}

func (pc *PaymentContext) RefundPayment(transactionID string, amount float64) error {
	if pc.processor == nil {
		return fmt.Errorf("no payment processor set")
	}
	return pc.processor.RefundPayment(transactionID, amount)
}

func (pc *PaymentContext) HandleWebhook(payload []byte, signature string) (*WebhookResult, error) {
	if pc.processor == nil {
		return nil, fmt.Errorf("no payment processor set")
	}
	return pc.processor.HandleWebhook(payload, signature)
}
