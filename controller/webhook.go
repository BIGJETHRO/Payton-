package controller

import (
	"app/db"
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
	Event string          `json:"event"`
	Data  TransferWebhook `json:"data"`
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
	case "transfer.success":
		handleTransferSuccess(webhookData)
	case "transfer.failed":
		handleTransferFailed(webhookData)
	case "transfer.reversed":
		handleTransferReversed(webhookData)
	default:
		// Handle unknown event type
	}

}

func handleTransferSuccess(data PaystackWebhookData) {
	err := db.UpdateTransactionStatus(data.Data.TransferCode, "Approved")
	if err != nil {
		log.Printf("Error updating transaction status: %v", err)
	}

}

func handleTransferFailed(data PaystackWebhookData) {
	resp, err := db.GetTransactionByToken(data.Data.TransferCode)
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

	err = db.UpdateTransactionStatus(data.Data.TransferCode, "Declined")
	if err != nil {
		log.Printf("Error updating transaction status: %v", err)
	}

	amount := strconv.Itoa(int(data.Data.Amount))
	if err != nil {
		log.Printf("Error parsing user ID: %v", err)
	}

	err = db.IncreaseWallet(response.ID, amount)
	if err != nil {
		log.Printf("Error increasing wallet: %v", err)
	}
}

func handleTransferReversed(data PaystackWebhookData) {
	handleTransferFailed(data)
	// Implement your transfer reversed logic here
}
