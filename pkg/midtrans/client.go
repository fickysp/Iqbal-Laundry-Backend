package midtrans

import (
	"bytes"
	"context"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	sandboxSnapBaseURL    = "https://app.sandbox.midtrans.com"
	productionSnapBaseURL = "https://app.midtrans.com"
	sandboxAPIBaseURL     = "https://api.sandbox.midtrans.com"
	productionAPIBaseURL  = "https://api.midtrans.com"
)

type TransactionDetails struct {
	OrderID     string `json:"order_id"`
	GrossAmount int64  `json:"gross_amount"`
}

type ItemDetail struct {
	ID       string `json:"id"`
	Price    int64  `json:"price"`
	Quantity int    `json:"quantity"`
	Name     string `json:"name"`
}

type CustomerDetails struct {
	FirstName string `json:"first_name,omitempty"`
	Email     string `json:"email,omitempty"`
	Phone     string `json:"phone,omitempty"`
}

type Callbacks struct {
	Finish string `json:"finish,omitempty"`
}

type SnapRequest struct {
	TransactionDetails TransactionDetails `json:"transaction_details"`
	ItemDetails        []ItemDetail       `json:"item_details,omitempty"`
	CustomerDetails    *CustomerDetails   `json:"customer_details,omitempty"`
	EnabledPayments    []string           `json:"enabled_payments,omitempty"`
	Callbacks          *Callbacks         `json:"callbacks,omitempty"`
}

type SnapResponse struct {
	Token       string `json:"token"`
	RedirectURL string `json:"redirect_url"`
}

type TransactionStatusResponse struct {
	StatusCode        string `json:"status_code"`
	StatusMessage     string `json:"status_message"`
	OrderID           string `json:"order_id"`
	GrossAmount       string `json:"gross_amount"`
	PaymentType       string `json:"payment_type"`
	TransactionStatus string `json:"transaction_status"`
	FraudStatus       string `json:"fraud_status"`
	SettlementTime    string `json:"settlement_time"`
}

type Client interface {
	IsConfigured() bool
	CreateSnapTransaction(ctx context.Context, req SnapRequest) (*SnapResponse, error)
	GetTransactionStatus(ctx context.Context, orderID string) (*TransactionStatusResponse, error)
}

type httpClient struct {
	serverKey   string
	snapBaseURL string
	apiBaseURL  string
	http        *http.Client
}

// NewClient creates a Midtrans HTTP client for Snap and Core API status checks.
func NewClient(serverKey string, isProduction bool) Client {
	snapURL := sandboxSnapBaseURL
	apiURL := sandboxAPIBaseURL
	if isProduction {
		snapURL = productionSnapBaseURL
		apiURL = productionAPIBaseURL
	}
	return NewClientWithBaseURLs(serverKey, snapURL, apiURL, nil)
}

// NewClientWithBaseURLs creates a Midtrans client with custom base URLs (primarily for tests).
func NewClientWithBaseURLs(serverKey, snapBaseURL, apiBaseURL string, hc *http.Client) Client {
	if hc == nil {
		hc = &http.Client{Timeout: 15 * time.Second}
	}
	return &httpClient{
		serverKey:   strings.TrimSpace(serverKey),
		snapBaseURL: strings.TrimRight(snapBaseURL, "/"),
		apiBaseURL:  strings.TrimRight(apiBaseURL, "/"),
		http:        hc,
	}
}

func (c *httpClient) IsConfigured() bool {
	return c != nil && c.serverKey != ""
}

func (c *httpClient) CreateSnapTransaction(ctx context.Context, req SnapRequest) (*SnapResponse, error) {
	if !c.IsConfigured() {
		return nil, errors.New("midtrans server key is empty")
	}

	payload, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal snap request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.snapBaseURL+"/snap/v1/transactions",
		bytes.NewReader(payload),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create snap request: %w", err)
	}
	httpReq.SetBasicAuth(c.serverKey, "")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("midtrans snap request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("failed to read midtrans snap response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, parseMidtransError(resp.StatusCode, body)
	}

	var snapResp SnapResponse
	if err := json.Unmarshal(body, &snapResp); err != nil {
		return nil, fmt.Errorf("failed to decode midtrans snap response: %w", err)
	}
	if snapResp.Token == "" || snapResp.RedirectURL == "" {
		return nil, errors.New("midtrans snap response missing token or redirect_url")
	}

	return &snapResp, nil
}

func (c *httpClient) GetTransactionStatus(ctx context.Context, orderID string) (*TransactionStatusResponse, error) {
	if !c.IsConfigured() {
		return nil, errors.New("midtrans server key is empty")
	}
	if strings.TrimSpace(orderID) == "" {
		return nil, errors.New("order_id is empty")
	}

	httpReq, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		fmt.Sprintf("%s/v2/%s/status", c.apiBaseURL, orderID),
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create status request: %w", err)
	}
	httpReq.SetBasicAuth(c.serverKey, "")
	httpReq.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("midtrans status request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("failed to read midtrans status response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, parseMidtransError(resp.StatusCode, body)
	}

	var statusResp TransactionStatusResponse
	if err := json.Unmarshal(body, &statusResp); err != nil {
		return nil, fmt.Errorf("failed to decode midtrans status response: %w", err)
	}

	return &statusResp, nil
}

// VerifySignature validates Midtrans SHA-512 webhook notification signature.
func VerifySignature(orderID, statusCode, grossAmount, serverKey, signatureKey string) bool {
	if signatureKey == "" || serverKey == "" {
		return false
	}
	sum := sha512.Sum512([]byte(orderID + statusCode + grossAmount + serverKey))
	expected := hex.EncodeToString(sum[:])
	return subtle.ConstantTimeCompare([]byte(strings.ToLower(signatureKey)), []byte(expected)) == 1
}

// TruncateField limits string length to match Midtrans API field constraints.
func TruncateField(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	if maxLen <= 0 || len(s) <= maxLen {
		return s
	}
	return s[:maxLen]
}

func parseMidtransError(statusCode int, body []byte) error {
	var errBody struct {
		ErrorMessages []string `json:"error_messages"`
		StatusMessage string   `json:"status_message"`
	}
	if err := json.Unmarshal(body, &errBody); err == nil {
		if len(errBody.ErrorMessages) > 0 {
			return fmt.Errorf("midtrans API error (%d): %s", statusCode, strings.Join(errBody.ErrorMessages, "; "))
		}
		if errBody.StatusMessage != "" {
			return fmt.Errorf("midtrans API error (%d): %s", statusCode, errBody.StatusMessage)
		}
	}
	return fmt.Errorf("midtrans API error (%d): %s", statusCode, strings.TrimSpace(string(body)))
}
