package payment_processors

import (
	"encoding/json"
	"errors"
	"fmt"
	"worldstore-api/internal/infrastructure/external/payment"

	"github.com/go-resty/resty/v2"
	"github.com/golang-jwt/jwt/v5"
)

// TwoC2PProcessor implements PaymentProcessor for 2C2P
type TwoC2PProcessor struct {
	jwtSecretMerchantKey string
	sendUrl              string
	merchantId           string
	merchantCountryCode  string
	backReturnUrl        string
	frontReturnUrl       string
}

// NewTwoC2PProcessor initializes 2C2P processor
func NewTwoC2PProcessor(jwtSecretMerchantKey, sendUrl, merchantId, merchantCountryCode, backReturnUrl, frontReturnUrl string) *TwoC2PProcessor {
	return &TwoC2PProcessor{
		jwtSecretMerchantKey: jwtSecretMerchantKey,
		sendUrl:              sendUrl,
		merchantId:           merchantId,
		merchantCountryCode:  merchantCountryCode,
		backReturnUrl:        backReturnUrl,
		frontReturnUrl:       frontReturnUrl,
	}
}

type PaymentData struct {
	InvoiceNo   string   `json:"invoice_no"`
	Description string   `json:"description"`
	Amount      float64  `json:"amount"`
	Additional  string   `json:"additional"`
	CusTokens   []string `json:"cus_tokens"`
}

func (t *TwoC2PProcessor) checkMerchantData() error {
	if t.merchantId == "" || t.jwtSecretMerchantKey == "" {
		return errors.New("Merchant data are not found.")
	}
	return nil
}

func (t *TwoC2PProcessor) createPayload(data PaymentData) (map[string]interface{}, error) {
	if err := t.checkMerchantData(); err != nil {
		return nil, err
	}

	payload := map[string]interface{}{
		"merchantID":        t.merchantId,
		"invoiceNo":         data.InvoiceNo,
		"description":       data.Description,
		"amount":            data.Amount,
		"currencyCode":      t.merchantCountryCode,
		"tokenize":          true,
		"paymentChannel":    []string{"CC", "QRC", "SGQR", "WEBPAY", "EWALLET", "KIOSK", "IPP", "CLOYALTY", "CRYPTO"},
		"backendReturnUrl":  t.backReturnUrl,
		"frontendReturnUrl": t.frontReturnUrl,
		"userDefined1":      data.Additional,
	}

	if len(data.CusTokens) > 0 {
		payload["customerToken"] = data.CusTokens
	}

	return payload, nil
}

func (t *TwoC2PProcessor) CreateJWToken(data PaymentData) (string, error) {
	payload, err := t.createPayload(data)
	if err != nil {
		return "", err
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims(payload))
	signedToken, err := token.SignedString([]byte(t.jwtSecretMerchantKey))
	if err != nil {
		return "", err
	}

	return signedToken, nil
}

func (t *TwoC2PProcessor) DecodeJWToken(tokenString string) (map[string]interface{}, error) {
	if tokenString == "" {
		return nil, errors.New("Token must be provided")
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(t.jwtSecretMerchantKey), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("Invalid token")
}

func (t *TwoC2PProcessor) ProcessPayment(amount float64, currency, customerID string) (string, error) {
	data := PaymentData{
		InvoiceNo:   "2",
		Description: "des",
		Amount:      amount,
		Additional:  "addidional",
		CusTokens:   []string{"1", "2"},
	}
	token, err := t.CreateJWToken(data)
	if err != nil {
		return "", err
	}

	client := resty.New()
	resp, err := client.R().
		SetHeader("Content-Type", "application/*+json").
		SetBody(map[string]string{"payload": token}).
		Post(t.sendUrl)

	if err != nil {
		return "", err
	}

	var responseData map[string]interface{}
	if err := json.Unmarshal(resp.Body(), &responseData); err != nil {
		return "", err
	}

	decodedData, err := t.DecodeJWToken(responseData["payload"].(string))
	if err != nil {
		return "", err
	}
	fmt.Println(decodedData)

	// data := map[string]interface{}{
	// 	"response_data": responseData,
	// 	"decode_data":   decodedData,
	// }, nil

	return "", nil
}

func (t *TwoC2PProcessor) RefundPayment(transactionID string, amount float64) error {
	// For now, stub or implement using Stripe's refund logic.
	return nil
}

func (s *TwoC2PProcessor) HandleWebhook(payload []byte, signature string) (*payment.WebhookResult, error) {
	return nil, nil
}
