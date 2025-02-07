package models

import (
	"encoding/json"
	"log"
	"strconv"
	"time"
)

// Transaction represents the formatted response structure for client
type Transaction struct {
	Amount          Float64String `json:"amount"`
	Status          string        `json:"status"`
	Phone           string        `json:"phone"`
	Email           string        `json:"email"`
	Name            *string       `json:"name,omitempty"`
	ProductName     string        `json:"product_name"`
	TransactionID   string        `json:"transaction_id"`
	TransactionDate string        `json:"transaction_date"`
	Type            string        `json:"type,omitempty"`
	TotalAmount     Float64String `json:"total_amount,omitempty"`
	Commission      Float64String `json:"commission,omitempty"`
	UniqueElement   string        `json:"unique_element,omitempty"`

	// Token related fields
	Token         *string `json:"token,omitempty"`          // Generic token field
	PurchasedCode *string `json:"purchased_code,omitempty"` // For some services

	// Electricity specific fields
	MainToken             *string        `json:"main_token,omitempty"`
	MainTokenDescription  *string        `json:"main_token_description,omitempty"`
	MainTokenUnits        *Float64String `json:"main_token_units,omitempty"`
	MainTokenTax          *Float64String `json:"main_token_tax,omitempty"`
	MainTokenAmount       *Float64String `json:"main_token_amount,omitempty"`
	BonusToken            *string        `json:"bonus_token,omitempty"`
	BonusTokenDescription *string        `json:"bonus_token_description,omitempty"`
	BonusTokenUnits       *Float64String `json:"bonus_token_units,omitempty"`

	// Cable specific fields
	CustomerID       *int    `json:"customer_id,omitempty"`
	SubscriptionType *string `json:"subscription_type,omitempty"`

	// Additional fields for postpaid electricity
	UtilityName       *string `json:"utility_name,omitempty"`
	ExchangeReference *string `json:"exchange_reference,omitempty"`
	Balance           *string `json:"balance,omitempty"`
}

// ApiResponse represents the complete API response structure
type ApiResponse struct {
	Code                string `json:"code"`
	ResponseDescription string `json:"response_description"`
	RequestID           string `json:"requestId"`
	Amount              string `json:"amount"`
	TransactionDate     struct {
		Date         string `json:"date"`
		TimezoneType int    `json:"timezone_type"`
		Timezone     string `json:"timezone"`
	} `json:"transaction_date"`
	Content *struct {
		Transactions struct {
			Amount        Float64String `json:"amount"`
			Status        string        `json:"status"`
			Phone         string        `json:"phone"`
			Email         string        `json:"email"`
			Name          *string       `json:"name,omitempty"`
			ProductName   string        `json:"product_name,omitempty"`
			TransactionID string        `json:"transactionId"`
			Type          string        `json:"type,omitempty"`
			TotalAmount   Float64String `json:"total_amount,omitempty"`
			Commission    Float64String `json:"commission,omitempty"`
			UniqueElement string        `json:"unique_element,omitempty"`
			CustomerID    *int          `json:"customer_id,omitempty"`
		} `json:"transactions"`
	} `json:"content,omitempty"`

	// Fields that might appear at root level
	PurchasedCode         *string        `json:"purchased_code,omitempty"`
	MainToken             *string        `json:"mainToken,omitempty"`
	MainTokenDescription  *string        `json:"mainTokenDescription,omitempty"`
	MainTokenUnits        *Float64String `json:"mainTokenUnits,omitempty"`
	MainTokenTax          *Float64String `json:"mainTokenTax,omitempty"`
	MainsTokenAmount      *Float64String `json:"mainsTokenAmount,omitempty"`
	BonusToken            *string        `json:"bonusToken,omitempty"`
	BonusTokenDescription *string        `json:"bonusTokenDescription,omitempty"`
	BonusTokenUnits       *Float64String `json:"bonusTokenUnits,omitempty"`
	UtilityName           *string        `json:"utilityName,omitempty"`
	ExchangeReference     *string        `json:"exchangeReference,omitempty"`
	Balance               *string        `json:"balance,omitempty"`
}

// Float64String custom type for handling both string and number values
type Float64String float64

func (f *Float64String) UnmarshalJSON(data []byte) error {
	// Try as string first
	var stringValue string
	if err := json.Unmarshal(data, &stringValue); err == nil {
		value, err := strconv.ParseFloat(stringValue, 64)
		if err != nil {
			return err
		}
		*f = Float64String(value)
		return nil
	}

	// Try as float64
	var floatValue float64
	if err := json.Unmarshal(data, &floatValue); err != nil {
		return err
	}
	*f = Float64String(floatValue)
	return nil
}

func FormatResponse(apiResp []byte, serviceType string) (*Transaction, error) {
	log.Println("Raw API Response:", string(apiResp))

	var response ApiResponse
	if err := json.Unmarshal(apiResp, &response); err != nil {
		return nil, err
	}

	// Handle transaction date formatting
	formattedDate := "N/A"
	if response.TransactionDate.Date != "" {
		// Parse the date string which is in format "2019-07-23 10:17:16.000000"
		parsedDate, err := time.Parse("2006-01-02 15:04:05.000000", response.TransactionDate.Date)
		if err == nil {
			formattedDate = parsedDate.Format("Jan 2, 2006")
		}
	}

	// Create base transaction
	transaction := &Transaction{
		TransactionDate: formattedDate,
		Status:          response.Content.Transactions.Status,
		Phone:           response.Content.Transactions.Phone,
		Email:           response.Content.Transactions.Email,
		Name:            response.Content.Transactions.Name,
		ProductName:     response.Content.Transactions.ProductName,
		TransactionID:   response.Content.Transactions.TransactionID,
		Amount:          response.Content.Transactions.Amount,
		Type:            response.Content.Transactions.Type,
		TotalAmount:     response.Content.Transactions.TotalAmount,
		Commission:      response.Content.Transactions.Commission,
		UniqueElement:   response.Content.Transactions.UniqueElement,
	}

	// Add service-specific fields
	switch serviceType {
	case "electricity-bill":
		transaction.Token = response.MainToken
		transaction.MainToken = response.MainToken
		transaction.MainTokenDescription = response.MainTokenDescription
		transaction.MainTokenUnits = response.MainTokenUnits
		transaction.MainTokenTax = response.MainTokenTax
		transaction.MainTokenAmount = response.MainsTokenAmount
		transaction.BonusToken = response.BonusToken
		transaction.BonusTokenDescription = response.BonusTokenDescription
		transaction.BonusTokenUnits = response.BonusTokenUnits
		transaction.UtilityName = response.UtilityName
		transaction.ExchangeReference = response.ExchangeReference
		transaction.Balance = response.Balance
		transaction.PurchasedCode = response.PurchasedCode

	case "cable-tv":
		transaction.CustomerID = response.Content.Transactions.CustomerID
		transaction.PurchasedCode = response.PurchasedCode

	case "airtime", "data":
		transaction.PurchasedCode = response.PurchasedCode
	}

	return transaction, nil
}
