package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"worldstore-api/internal/constant"
	"worldstore-api/internal/infrastructure/external/payment"
	payment_processors "worldstore-api/internal/infrastructure/external/payment/processors"

	_ "github.com/joho/godotenv/autoload"
)

// PaymentService manages payment operations
type PaymentService struct {
	paymentGatewayService        *PaymentGatewayService
	paymentTransactionService    *PaymentTransactionService
	paymentTransactionLogService *PaymentTransactionLogService
}

func NewPaymentService(
	paymentGatewayService *PaymentGatewayService,
	paymentTransactionService *PaymentTransactionService,
	paymentTransactionLogService *PaymentTransactionLogService,
) *PaymentService {
	return &PaymentService{
		paymentGatewayService,
		paymentTransactionService,
		paymentTransactionLogService,
	}
}

func (ps *PaymentService) getActivePaymentGateway() (payment.PaymentProcessor, error) {
	// find active payment gateway
	gateway, err := ps.paymentGatewayService.FindByActive()
	if err != nil {
		return nil, err
	}

	switch gateway.UniqueName {
	case constant.Stripe:
		stripeKey := os.Getenv("STRIPE_KEY")
		stripeReturnDomain := os.Getenv("STRIPE_RETURN_URL")
		stripeProcessor := payment_processors.NewStripeProcessor(stripeKey, stripeReturnDomain)
		context := payment.NewPaymentContext(stripeProcessor)
		return context, nil
	// case constant.TwoC2P:
	// 	twoC2PProcessor := payment_processors.NewTwoC2PProcessor("two-c2p-key")
	// 	context := payment.NewPaymentContext(twoC2PProcessor)
	// 	return context, nil
	default:
		return nil, errors.New("payment gateway not found")
	}
}

func (ps *PaymentService) ProcessPayment(amount float64, currency string, bookingId int) (string, error) {
	gateway, err := ps.paymentGatewayService.FindByActive()
	if err != nil {
		return "", err
	}
	context, err := ps.getActivePaymentGateway()
	if err != nil {
		return "", err
	}
	paymentTransaction, err := ps.paymentTransactionService.PendingPaymentTransaction(amount, gateway.ID, bookingId)
	if err != nil {
		return "", err
	}
	paymentData := map[string]string{
		"amount":     strconv.FormatFloat(amount, 'f', -1, 64),
		"currency":   currency,
		"booking_id": strconv.Itoa(bookingId),
	}

	paymentDataJSON, err := json.Marshal(paymentData)
	if err != nil {
		return "", fmt.Errorf("failed to marshal payment data: %w", err)
	}
	_, err = ps.paymentTransactionLogService.StartPaymentTransaction(string(paymentDataJSON), paymentTransaction.ID)
	if err != nil {
		return "", err
	}
	paymentUrl, err := context.ProcessPayment(amount, currency, paymentTransaction.ID)
	if err != nil {
		return "", err
	}
	_, err = ps.paymentTransactionLogService.ProcessPaymentTransaction(string(paymentDataJSON), paymentTransaction.ID)
	if err != nil {
		return "", err
	}
	return paymentUrl, nil
}

// Checkout processes the payment and stores transaction
func (ps *PaymentService) Checkout(amount float64, currency string, bookingId int) (string, error) {
	paymentUrl, err := ps.ProcessPayment(amount, currency, bookingId)
	if err != nil {
		return "", err
	}
	return paymentUrl, nil
}

func (ps *PaymentService) HandleWebhook(payload []byte, signature string) (*payment.WebhookResult, error) {
	context, err := ps.getActivePaymentGateway()
	if err != nil {
		return nil, err
	}
	data, err := context.HandleWebhook(payload, signature)
	if err != nil {
		return nil, err
	}
	fmt.Print(data)
	paymentDataJSON, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payment data: %w", err)
	}
	paymentTransactionId, err := strconv.Atoi(data.PaymentTransactionID)
	if err != nil {
		return nil, err
	}
	_, err = ps.paymentTransactionLogService.CompletePaymentTransaction(string(paymentDataJSON), paymentTransactionId)
	if err != nil {
		return nil, err
	}
	_, err = ps.paymentTransactionService.SuccessPaymentTransaction(paymentTransactionId, data.Currency, data.TransactionID, data.PaymentMethod)
	if err != nil {
		return nil, err
	}
	return data, nil
}
