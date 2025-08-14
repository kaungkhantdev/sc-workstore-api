package payment

type PaymentProcessor interface {
	ProcessPayment(amount float64, currency string, paymentTransactionID int) (string, error)
	RefundPayment(transactionID string, amount float64) error
	HandleWebhook(payload []byte, signature string) (*WebhookResult, error)
}
