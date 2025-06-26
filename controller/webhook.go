package controller

import (
	"app/db"
	"app/helper"
	"app/mail"
	"app/models"
	"app/notification"
	"app/safehaven"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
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

func HandlePaystackWebhook(w http.ResponseWriter, r *http.Request) {
	log.Printf("INFO: Received Paystack webhook request from %s", r.RemoteAddr)

	if r.Method != http.MethodPost {
		log.Printf("ERROR: Invalid request method %s from %s", r.Method, r.RemoteAddr)
		http.Error(w, "Invalid request method", http.StatusBadRequest)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("ERROR: Failed to read request body: %v", err)
		http.Error(w, "Error reading request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// // Signature Verification
	signature := r.Header.Get("X-Paystack-Signature")
	secret := models.PaystackSecretKey

	hash := hmac.New(sha512.New, []byte(secret))
	hash.Write(body)
	computedHash := hex.EncodeToString(hash.Sum(nil))

	if computedHash != signature {
		log.Printf("WARNING: Invalid signature received. Expected: %s, Got: %s", computedHash, signature)
		http.Error(w, "Invalid signature", http.StatusUnauthorized)
		return
	}

	var webhookData PaystackWebhookData
	if err := json.Unmarshal(body, &webhookData); err != nil {
		log.Printf("ERROR: Failed to parse webhook data: %v", err)
		http.Error(w, "Error parsing webhook data", http.StatusBadRequest)
		return
	}

	log.Printf("INFO: Processing webhook event: %s", webhookData.Event)

	// Handle different webhook events
	switch webhookData.Event {
	case "charge.success":
		var chargeData ChargeWebhook
		rawData, _ := json.Marshal(webhookData.Data)
		if err := json.Unmarshal(rawData, &chargeData); err != nil {
			log.Printf("ERROR: Failed to parse charge data: %v", err)
			return
		}
		log.Printf("INFO: Processing successful charge for customer: %s, amount: %d",
			chargeData.Customer.Email, chargeData.Amount)
		handleFundingSuccessful(chargeData)

	case "transfer.success", "transfer.failed", "transfer.reversed":
		var transferData TransferWebhook
		rawData, _ := json.Marshal(webhookData.Data)
		if err := json.Unmarshal(rawData, &transferData); err != nil {
			log.Printf("ERROR: Failed to parse transfer data: %v", err)
			return
		}

		log.Printf("INFO: Processing transfer event: %s for transfer code: %s",
			webhookData.Event, transferData.TransferCode)

		switch webhookData.Event {
		case "transfer.success":
			handleTransferSuccess(transferData)
		case "transfer.failed":
			handleTransferFailed(transferData)
		case "transfer.reversed":
			handleTransferReversed(transferData)
		}

	default:
		log.Printf("WARNING: Unhandled webhook event received: %s", webhookData.Event)
	}

	log.Printf("INFO: Successfully processed webhook event: %s", webhookData.Event)
}

// --- SafeHaven Webhook Handler ---

// HandleSafeHavenWebhook processes incoming webhooks from SafeHaven for virtual account transfers.
func HandleSafeHavenWebhook(w http.ResponseWriter, r *http.Request) {
	log.Printf("INFO: Received SafeHaven webhook request from %s", r.RemoteAddr)

	if r.Method != http.MethodPost {
		log.Printf("ERROR: Invalid request method %s from %s", r.Method, r.RemoteAddr)
		http.Error(w, "Invalid request method", http.StatusBadRequest)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("ERROR: Failed to read request body for SafeHaven webhook: %v", err)
		http.Error(w, "Error reading request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var webhookData safehaven.SafeHavenWebhookData
	if err := json.Unmarshal(body, &webhookData); err != nil {
		log.Printf("ERROR: Failed to parse SafeHaven webhook data: %v, Body: %s", err, string(body))
		http.Error(w, "Error parsing webhook data", http.StatusBadRequest)
		return
	}

	log.Printf("INFO: Processing SafeHaven webhook event: %s, PaymentReference: %s", webhookData.Type, webhookData.Data.PaymentReference)

	// Verify event type
	if webhookData.Type != "virtualAccount.transfer" {
		log.Printf("WARNING: Unhandled SafeHaven webhook event type: %s", webhookData.Type)
		w.WriteHeader(http.StatusOK) // Acknowledge and ignore
		return
	}

	transferData := webhookData.Data
	externalReference := transferData.PaymentReference // Assuming paymentReference is the externalReference used

	// Fetch the funding request from your database using the externalReference
	fundingReq, err := db.GetFundingRequestByExternalReference(externalReference)
	if err != nil {
		log.Printf("ERROR: Failed to fetch funding request for external reference %s: %v", externalReference, err)
		w.WriteHeader(http.StatusOK) // Acknowledge to SafeHaven, but log internal error
		return
	}

	// Determine status based on SafeHaven's webhook status
	switch transferData.Status {
	case "Completed":
		log.Printf("INFO: Virtual account transfer completed for external reference: %s, Amount: %.2f", externalReference, transferData.Amount)

		// Update funding request status in DB
		if err := db.UpdateFundingRequestStatus(externalReference, "completed"); err != nil {
			log.Printf("ERROR: Failed to update funding request status to completed for %s: %v", externalReference, err)
			w.WriteHeader(http.StatusOK)
			return
		}

		user, err := db.GetUserbyId(fundingReq.UserID)
		if err != nil {
			log.Printf("ERROR: Failed to retrieve user %d for funding: %v", fundingReq.UserID, err)
			w.WriteHeader(http.StatusOK)
			return
		}

		amountStr := strconv.FormatFloat(transferData.Amount, 'f', 2, 64)
		if err := db.IncreaseWallet(user.ID, amountStr); err != nil {
			log.Printf("ERROR: Failed to increase wallet balance for user %d, amount %s: %v", user.ID, amountStr, err)
			w.WriteHeader(http.StatusOK)
			return
		}

		// Delete the virtual account
		if _, err := safehaven.DeleteVirtualAccount(transferData.VirtualAccount); err != nil {
			log.Printf("ERROR: Failed to delete SafeHaven virtual account %s: %v", transferData.VirtualAccount, err)
			// Log but don't return error to webhook sender, as funding was successful
		} else {
			log.Printf("INFO: Successfully deleted SafeHaven virtual account %s", transferData.VirtualAccount)
		}

		// Save transaction record (optional, might already be handled by funding request)
		date := helper.GetDate()
		time := helper.GetTime()
		SaveTransactionv2("assets/images/funding_successful.svg", "Virtual Account Funding", date, time, amountStr, "Approved", strconv.Itoa(user.ID), transferData.PaymentReference, "Virtual Account Funding")

		// Send notification
		fcmClient, err := notification.NewFCMClient()
		if err != nil {
			log.Printf("Failed to create FCM client for webhook notification: %v", err)
		} else if user.DeviceId != nil {
			title := "Wallet Funded Successfully"
			body := fmt.Sprintf("Your wallet has been credited with NGN %.2f via virtual account.", transferData.Amount)
			sendNotification(fcmClient, *user.DeviceId, title, body, "Funding", "", amountStr, user.Fullname, "successful", "", date, time)
		}

	case "Failed":
		log.Printf("INFO: Virtual account transfer failed for external reference: %s, Reason: %s", externalReference, transferData.ResponseMessage)
		// Update funding request status in DB
		if err := db.UpdateFundingRequestStatus(externalReference, "failed"); err != nil {
			log.Printf("ERROR: Failed to update funding request status to failed for %s: %v", externalReference, err)
		}
		// Optionally, delete the virtual account if it failed and won't be retried
		if _, err := safehaven.DeleteVirtualAccount(transferData.VirtualAccount); err != nil {
			log.Printf("ERROR: Failed to delete SafeHaven virtual account %s after failure: %v", transferData.VirtualAccount, err)
		}
		// No wallet update needed as it failed.

	default:
		log.Printf("WARNING: Unhandled SafeHaven transfer status: %s for external reference: %s", transferData.Status, externalReference)
	}

	w.WriteHeader(http.StatusOK) // Always respond 200 OK to webhooks to avoid retries
	log.Printf("INFO: Successfully processed SafeHaven webhook event: %s", webhookData.Type)
}

func handleFundingSuccessful(data ChargeWebhook) {
	log.Printf("INFO: Updating balance for customer: %s, amount: %d",
		data.Customer.Email, data.Amount)

	amount := data.Amount / 100
	err := db.UpdateBalance(data.Customer.Email, strconv.FormatInt(amount, 10))
	if err != nil {
		log.Printf("ERROR: Failed to update balance for customer %s: %v",
			data.Customer.Email, err)
		return
	}

	user, err := db.GetUserbyEmail(data.Customer.Email)
	if err != nil {
		log.Printf("ERROR: Failed to update balance for customer %s: %v",
			data.Customer.Email, err)
		return
	}

	// Divide amount by 100 before converting to string
	amountStr := strconv.FormatInt(data.Amount/100, 10)

	date := helper.GetDate()
	time := helper.GetTime()
	SaveTransactionv2("assets/images/transfer.svg", "Funding", date, time, amountStr, "Approved", strconv.Itoa(user.ID), data.Reference, "Funding")

	// Initialize FCM client for notifications
	fcmClient, err := notification.NewFCMClient()
	if err != nil {
		log.Printf("Failed to create FCM client: %v", err)
		// Continue processing even if notification client fails
	}

	if fcmClient != nil && user.DeviceId != nil {
		title := "Funding Successful"
		body := fmt.Sprintf("Successfully credited your account NGN %s", amountStr)

		messageID, notifyErr := fcmClient.SendNotification(
			*user.DeviceId,
			title,
			body,
			map[string]string{
				"serviceType": "Funding",
				"amount":      amountStr,
				"recipient":   user.Fullname,
				"status":      "Successful",
			},
		)

		if notifyErr != nil {
			log.Printf("Error sending failure notification: %v", notifyErr)
		} else {
			log.Printf("Successfully sent failure notification with ID: %s", messageID)
		}
	}

	log.Printf("INFO: Sending transaction email to customer: %s", data.Customer.Email)
	mail.FundingMail(
		data.Customer.FirstName,
		amountStr, // Use the correctly formatted amount
		data.Channel,
		data.Currency,
		data.Customer.Email,
	)
	log.Printf("INFO: Successfully processed funding for customer: %s", data.Customer.Email)

}

func handleTransferSuccess(data TransferWebhook) {
	log.Printf("INFO: Processing successful transfer for transfer code: %s", data.TransferCode)

	err := db.UpdateTransactionStatus(data.TransferCode, "Approved")
	if err != nil {
		log.Printf("ERROR: Failed to update transaction status for transfer %s: %v",
			data.TransferCode, err)
		return
	}

	log.Printf("INFO: Successfully processed transfer success for code: %s", data.TransferCode)
}

func handleTransferFailed(data TransferWebhook) {
	log.Printf("INFO: Processing failed transfer for transfer code: %s", data.TransferCode)

	resp, err := db.GetTransactionByToken(data.TransferCode)
	if err != nil {
		log.Printf("ERROR: Failed to fetch transaction for transfer code %s: %v",
			data.TransferCode, err)
		return
	}

	userId, err := strconv.Atoi(resp.User)
	if err != nil {
		log.Printf("ERROR: Failed to parse user ID for transfer %s: %v",
			data.TransferCode, err)
		return
	}

	response, err := db.GetUserbyId(userId)
	if err != nil {
		log.Printf("ERROR: Failed to fetch user details for ID %d: %v", userId, err)
		return
	}

	err = db.UpdateTransactionStatus(data.TransferCode, "Declined")
	if err != nil {
		log.Printf("ERROR: Failed to update transaction status to Declined for transfer %s: %v",
			data.TransferCode, err)
		return
	}

	amount := strconv.Itoa(int(data.Amount))
	err = db.IncreaseWallet(response.ID, amount)
	if err != nil {
		log.Printf("ERROR: Failed to increase wallet balance for user %d: %v",
			response.ID, err)
		return
	}

	// Initialize FCM client for notifications
	fcmClient, err := notification.NewFCMClient()
	if err != nil {
		log.Printf("Failed to create FCM client: %v", err)
		// Continue processing even if notification client fails
	}

	if fcmClient != nil && response.DeviceId != nil {
		title := "Withdrawal Failed"
		body := fmt.Sprintf("Withdrawal of NGN %s failed", amount)

		messageID, notifyErr := fcmClient.SendNotification(
			*response.DeviceId,
			title,
			body,
			map[string]string{
				"serviceType": "Withdrawal",
				"amount":      amount,
				"recipient":   response.Fullname,
				"status":      "failed",
			},
		)

		if notifyErr != nil {
			log.Printf("Error sending failure notification: %v", notifyErr)
		} else {
			log.Printf("Successfully sent failure notification with ID: %s", messageID)
		}
	}

	log.Printf("INFO: Successfully processed transfer failure for code: %s", data.TransferCode)
}

func handleTransferReversed(data TransferWebhook) {
	log.Printf("INFO: Processing reversed transfer for transfer code: %s", data.TransferCode)
	handleTransferFailed(data)
	log.Printf("INFO: Successfully processed transfer reversal for code: %s", data.TransferCode)
}
