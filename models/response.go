package models

import (
	"encoding/json"
	"log"
	"time"
)

// Transaction represents the formatted response structure
type Transaction struct {
	Amount              int     `json:"amount"`
	Token              *string  `json:"token,omitempty"`
	Status             string   `json:"status"`
	Phone              string   `json:"phone"`
	Email              string   `json:"email"`
	Name              *string   `json:"name,omitempty"`
	ProductName        string   `json:"product_name"`
	TransactionID      string   `json:"transaction_id"`
	TransactionDate    string   `json:"transaction_date"`
	// Additional electricity-specific fields
	MainToken          *string  `json:"main_token,omitempty"`
	MainTokenUnits    *string  `json:"main_token_units,omitempty"`
	MainTokenTax      *float64  `json:"main_token_tax,omitempty"`
	MainTokenAmount   *float64  `json:"main_token_amount,omitempty"`
}

// ApiResponse represents the raw API response structure
type ApiResponse struct {
	Code            string `json:"code"`
	Content         struct {
		Transactions struct {
			Amount          int      `json:"amount"`
			Token          *string   `json:"purchased_code,omitempty"`
			Status         string    `json:"status"`
			Phone          string    `json:"phone"`
			Email          string    `json:"email"`
			Name          *string    `json:"name,omitempty"`
			ProductName    string    `json:"product_name"`
			TransactionID  string    `json:"transactionId"`
		} `json:"transactions"`
	} `json:"content"`
	TransactionDate    struct {
		Date string `json:"date"`
	} `json:"transaction_date"`
	// Additional electricity-specific fields
	MainToken              *string  `json:"token,omitempty"`
	MainTokenUnits        *string  `json:"units,omitempty"`
	MainTokenTax          *float64  `json:"taxAmount,omitempty"`
	MainTokenAmount       *float64  `json:"tokenAmount,omitempty"`
	PurchasedCode            *string  `json:"purchased_code,omitempty"`
}

func FormatResponse(apiResp []byte, serviceType string) (*Transaction, error) {
	log.Println("Raw API Response:", string(apiResp))
	
	var response ApiResponse
	if err := json.Unmarshal(apiResp, &response); err != nil {
		return nil, err
	}

	// Handle missing or invalid date
	var formattedDate string
	if response.TransactionDate.Date != "" {
		parsedDate, err := time.Parse("2006-01-02 15:04:05.000000", response.TransactionDate.Date)
		if err != nil {
			return nil, err
		}
		formattedDate = parsedDate.Format("Jan 2, 2006")
	} else {
		formattedDate = "N/A"
	}

	// Prepare transaction response
	transaction := &Transaction{
		Amount:          response.Content.Transactions.Amount,
		Status:          response.Content.Transactions.Status,
		Phone:           response.Content.Transactions.Phone,
		Email:           response.Content.Transactions.Email,
		Name:            response.Content.Transactions.Name,
		ProductName:     response.Content.Transactions.ProductName,
		TransactionID:   response.Content.Transactions.TransactionID,
		TransactionDate: formattedDate,
	}

	// Include token and electricity-specific fields only if serviceType is "electricity"
	if serviceType == "electricity-bill" {
		transaction.Token = response.MainToken
		transaction.MainToken = response.MainToken
		transaction.MainTokenUnits = response.MainTokenUnits
		transaction.MainTokenTax = response.MainTokenTax
		transaction.MainTokenAmount = response.MainTokenAmount

	}

	return transaction, nil
}