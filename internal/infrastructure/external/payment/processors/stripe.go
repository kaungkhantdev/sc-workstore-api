package payment_processors

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"worldstore-api/internal/infrastructure/external/payment"

	_ "github.com/joho/godotenv/autoload"
	"github.com/stripe/stripe-go/v81"
	"github.com/stripe/stripe-go/v81/checkout/session"
	"github.com/stripe/stripe-go/webhook"
)

type StripeProcessor struct {
	SecretKey    string
	ReturnDomain string
}

func NewStripeProcessor(secretKey, returnDomain string) *StripeProcessor {
	return &StripeProcessor{SecretKey: secretKey, ReturnDomain: returnDomain}
}

func (stripeProcessor *StripeProcessor) ProcessPayment(
	amount float64,
	currency string,
	paymentTransactionID int,
) (string, error) {
	paymentTransactionIDStr := strconv.Itoa(paymentTransactionID)

	stripe.Key = stripeProcessor.SecretKey
	domain := stripeProcessor.ReturnDomain

	params := &stripe.CheckoutSessionParams{
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{
					Currency: stripe.String(string(stripe.CurrencyTHB)),
					ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{
						Name: stripe.String("Storage"),
					},
					UnitAmount: stripe.Int64(2000),
				},
				Quantity: stripe.Int64(1),
			},
		},
		Mode:       stripe.String(string(stripe.CheckoutSessionModePayment)),
		SuccessURL: stripe.String(domain + "?success=true&payment_transaction_id=" + paymentTransactionIDStr),
		CancelURL:  stripe.String(domain + "?success=false&payment_transaction_id=" + paymentTransactionIDStr),
		PaymentIntentData: &stripe.CheckoutSessionPaymentIntentDataParams{
			Metadata: map[string]string{
				"payment_transaction_id": paymentTransactionIDStr,
			},
		},
	}

	s, err := session.New(params)
	if err != nil {
		log.Printf("session.New: %v", err)
		return "", err
	}

	return s.URL, nil
}

func (stripeProcessor *StripeProcessor) RefundPayment(transactionID string, amount float64) error {
	// For now, stub or implement using Stripe's refund logic.
	return nil
}

func (s *StripeProcessor) HandleWebhook(payload []byte, signature string) (*payment.WebhookResult, error) {
	endpointSecret := os.Getenv("STRIPE_WEBHOOK_SECRET")
	if endpointSecret == "" {
		fmt.Print("missing STRIPE_WEBHOOK_SECRET")
		return nil, errors.New("missing STRIPE_WEBHOOK_SECRET")
	}

	event, err := webhook.ConstructEvent(payload, signature, endpointSecret)
	if err != nil {
		fmt.Print("error verifying webhook signature: %w", err)
		return nil, fmt.Errorf("error verifying webhook signature: %w", err)
	}

	switch event.Type {
	case "payment_intent.succeeded":
		var pi stripe.PaymentIntent
		if err := json.Unmarshal(event.Data.Raw, &pi); err != nil {
			return nil, fmt.Errorf("error parsing payment_intent.succeeded payload: %w", err)
		}

		paymentMethod := ""
		if len(pi.PaymentMethodTypes) > 0 {
			paymentMethod = pi.PaymentMethodTypes[0]
		}
		// fmt.Fprintf(os.Stderr, "%s\n", string(event.Data.Raw))
		return &payment.WebhookResult{
			EventType:            event.Type,
			TransactionID:        pi.ID,
			PaymentStatus:        string(pi.Status),
			PaymentMethod:        paymentMethod,
			Currency:             string(pi.Currency),
			PaymentTransactionID: pi.Metadata["payment_transaction_id"],
			AdditionalInfo: map[string]interface{}{
				"amount":   pi.Amount,
				"customer": pi.Customer,
				"created":  pi.Created,
			},
		}, nil

	// case "checkout.session.completed":
	// 	var session stripe.CheckoutSession
	// 	if err := json.Unmarshal(event.Data.Raw, &session); err != nil {
	// 		return nil, fmt.Errorf("error parsing checkout.session.completed payload: %w", err)
	// 	}

	// 	fmt.Fprintf(os.Stderr, "%s\n", string(event.Data.Raw))
	// 	return &payment.WebhookResult{
	// 		EventType:     event.Type,
	// 		TransactionID: session.PaymentIntent.ID,
	// 		PaymentStatus: string(session.PaymentStatus),
	// 		PaymentMethod: "", // Optional: can be filled if you retrieve PaymentIntent details separately
	// 		Currency:      string(session.Currency),
	// 		AdditionalInfo: map[string]interface{}{
	// 			"amount_total": session.AmountTotal,
	// 			"customer":     session.Customer,
	// 			"created":      session.Created,
	// 			"session_id":   session.ID,
	// 		},
	// 	}, nil

	// case "payment_method.attached":
	// 	var pm stripe.PaymentMethod
	// 	if err := json.Unmarshal(event.Data.Raw, &pm); err != nil {
	// 		return nil, fmt.Errorf("error parsing payment_method.attached payload: %w", err)
	// 	}
	// 	fmt.Fprintf(os.Stderr, "%s\n", string(event.Data.Raw))
	// 	return &payment.WebhookResult{
	// 		EventType:     event.Type,
	// 		TransactionID: pm.ID,
	// 		AdditionalInfo: map[string]interface{}{
	// 			"type": pm.Type,
	// 		},
	// 	}, nil

	default:
		fmt.Fprintf(os.Stderr, "Unhandled event type: %s\n", event.Type)
		return &payment.WebhookResult{
			EventType: event.Type,
		}, nil
	}
}
