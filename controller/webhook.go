package controller

import (
	"app/db"
	"app/mail"
	"app/models"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
)

type PaystackWebhookData struct {
	Event string      `json:"event"`
	Data  interface{} `json:"data"`
}

// ChargeWebhook represents the structure for charge.success events
type ChargeWebhook struct {
	ID              int64         `json:"id"`
	Domain          string        `json:"domain"`
	Status          string        `json:"status"`
	Reference       string        `json:"reference"`
	Amount          int64         `json:"amount"`
	Message         interface{}   `json:"message"`
	GatewayResponse string        `json:"gateway_response"`
	PaidAt          string        `json:"paid_at"`
	CreatedAt       string        `json:"created_at"`
	Channel         string        `json:"channel"`
	Currency        string        `json:"currency"`
	IPAddress       string        `json:"ip_address"`
	Metadata        interface{}   `json:"metadata"`
	Log             Log           `json:"log"`
	Fees            interface{}   `json:"fees"`
	Customer        Customer      `json:"customer"`
	Authorization   Authorization `json:"authorization"`
	Plan            interface{}   `json:"plan"`
}

type Log struct {
	TimeSpent      int         `json:"time_spent"`
	Attempts       int         `json:"attempts"`
	Authentication string      `json:"authentication"`
	Errors         int         `json:"errors"`
	Success        bool        `json:"success"`
	Mobile         bool        `json:"mobile"`
	Input          []string    `json:"input"`
	Channel        interface{} `json:"channel"`
	History        []History   `json:"history"`
}

type History struct {
	Type    string `json:"type"`
	Message string `json:"message"`
	Time    int    `json:"time"`
}

type Customer struct {
	ID           int64       `json:"id"`
	FirstName    string      `json:"first_name"`
	LastName     string      `json:"last_name"`
	Email        string      `json:"email"`
	CustomerCode string      `json:"customer_code"`
	Phone        interface{} `json:"phone"`
	Metadata     interface{} `json:"metadata"`
	RiskAction   string      `json:"risk_action"`
}

type Authorization struct {
	AuthorizationCode string `json:"authorization_code"`
	Bin               string `json:"bin"`
	Last4             string `json:"last4"`
	ExpMonth          string `json:"exp_month"`
	ExpYear           string `json:"exp_year"`
	CardType          string `json:"card_type"`
	Bank              string `json:"bank"`
	CountryCode       string `json:"country_code"`
	Brand             string `json:"brand"`
	AccountName       string `json:"account_name"`
}

type TransferWebhook struct {
	Amount        int64       `json:"amount"`
	Currency      string      `json:"currency"`
	Domain        string      `json:"domain"`
	Failures      interface{} `json:"failures"`
	ID            int64       `json:"id"`
	Integration   Integration `json:"integration"`
	Reason        string      `json:"reason"`
	Reference     string      `json:"reference"`
	Source        string      `json:"source"`
	SourceDetails interface{} `json:"source_details"`
	Status        string      `json:"status"`
	TitanCode     interface{} `json:"titan_code"`
	TransferCode  string      `json:"transfer_code"`
	TransferredAt string      `json:"transferred_at"`
	Recipient     Recipient   `json:"recipient"`
	Session       Session     `json:"session"`
	CreatedAt     string      `json:"created_at"`
	UpdatedAt     string      `json:"updated_at"`
}

type Integration struct {
	ID           int64  `json:"id"`
	IsLive       bool   `json:"is_live"`
	BusinessName string `json:"business_name"`
}

type Recipient struct {
	Active        bool        `json:"active"`
	Currency      string      `json:"currency"`
	Description   string      `json:"description"`
	Domain        string      `json:"domain"`
	Email         string      `json:"email"`
	ID            int64       `json:"id"`
	Integration   int64       `json:"integration"`
	Metadata      interface{} `json:"metadata"`
	Name          string      `json:"name"`
	RecipientCode string      `json:"recipient_code"`
	Type          string      `json:"type"`
	IsDeleted     bool        `json:"is_deleted"`
	Details       Details     `json:"details"`
	CreatedAt     string      `json:"created_at"`
	UpdatedAt     string      `json:"updated_at"`
}

type Details struct {
	AccountNumber     string `json:"account_number"`
	AccountName       string `json:"account_name"`
	BankCode          string `json:"bank_code"`
	BankName          string `json:"bank_name"`
	AuthorizationCode string `json:"authorization_code,omitempty"`
}

type Session struct {
	Provider string `json:"provider"`
	ID       string `json:"id"`
}

// ValidPaystackIPs contains the allowed Paystack IP addresses
var ValidPaystackIPs = []string{
	"52.31.139.75",
	"52.49.173.169",
	"52.214.14.220",
}

func HandlePaystackWebhook(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Enter the Paystack")
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusBadRequest)
		return
	}

	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		http.Error(w, "Invalid IP address", http.StatusBadRequest)
		return
	}

	isValidIP := false
	for _, validIP := range ValidPaystackIPs {
		if ip == validIP {
			isValidIP = true
			break
		}
	}

	if !isValidIP {
		http.Error(w, "Unauthorized IP address", http.StatusUnauthorized)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Verify signature
	signature := r.Header.Get("X-Paystack-Signature")
	secret := models.PaystackSecretKey // Make sure this is set in your environment

	hash := hmac.New(sha512.New, []byte(secret))
	hash.Write(body)
	computedHash := hex.EncodeToString(hash.Sum(nil))

	if computedHash != signature {
		http.Error(w, "Invalid signature", http.StatusUnauthorized)
		return
	}

	var webhookData PaystackWebhookData
	if err := json.Unmarshal(body, &webhookData); err != nil {
		http.Error(w, "Error parsing webhook data", http.StatusBadRequest)
		return
	}

	// Handle different webhook events
	switch webhookData.Event {
	case "charge.success":
		var chargeData ChargeWebhook
		rawData, _ := json.Marshal(webhookData.Data)
		if err := json.Unmarshal(rawData, &chargeData); err != nil {
			log.Printf("Error parsing charge data: %v", err)
			return
		}
		handleFundingSuccessful(chargeData)

	case "transfer.success", "transfer.failed", "transfer.reversed":
		var transferData TransferWebhook
		rawData, _ := json.Marshal(webhookData.Data)
		if err := json.Unmarshal(rawData, &transferData); err != nil {
			log.Printf("Error parsing transfer data: %v", err)
			return
		}

		switch webhookData.Event {
		case "transfer.success":
			handleTransferSuccess(transferData)
		case "transfer.failed":
			handleTransferFailed(transferData)
		case "transfer.reversed":
			handleTransferReversed(transferData)
		}

	default:
		log.Printf("Unhandled webhook event: %s", webhookData.Event)
	}

}

func handleFundingSuccessful(data ChargeWebhook) {
	err := db.UpdateBalance(data.Customer.Email, strconv.FormatInt(data.Amount, 10))
	if err != nil {
		log.Printf("Error updating balance: %v", err)
	}

	mail.TransactionMail(data.Customer.FirstName, strconv.FormatInt(data.Amount, 10), data.Channel, data.Currency, data.Customer.Email)

}

func handleTransferSuccess(data TransferWebhook) {
	err := db.UpdateTransactionStatus(data.TransferCode, "Approved")
	if err != nil {
		log.Printf("Error updating transaction status: %v", err)
	}

}

func handleTransferFailed(data TransferWebhook) {
	resp, err := db.GetTransactionByToken(data.TransferCode)
	if err != nil {
		log.Printf("Error updating transaction status: %v", err)
	}

	userId, err := strconv.Atoi(resp.User)
	if err != nil {
		log.Printf("Error parsing user ID: %v", err)
	}

	response, err := db.GetUserbyId(userId)
	if err != nil {
		log.Printf("Error fetching user: %v", err)
	}

	err = db.UpdateTransactionStatus(data.TransferCode, "Declined")
	if err != nil {
		log.Printf("Error updating transaction status: %v", err)
	}

	amount := strconv.Itoa(int(data.Amount))
	if err != nil {
		log.Printf("Error parsing user ID: %v", err)
	}

	err = db.IncreaseWallet(response.ID, amount)
	if err != nil {
		log.Printf("Error increasing wallet: %v", err)
	}
}

func handleTransferReversed(data TransferWebhook) {
	handleTransferFailed(data)
	// Implement your transfer reversed logic here
}
