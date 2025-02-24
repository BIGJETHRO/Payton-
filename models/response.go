package models

import (
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"time"
)

type FlexibleAmount string

func (fa *FlexibleAmount) UnmarshalJSON(data []byte) error {
	// Try unmarshaling as string first
	var strValue string
	if err := json.Unmarshal(data, &strValue); err == nil {
		*fa = FlexibleAmount(strValue)
		return nil
	}

	// If string unmarshal fails, try as number
	var floatValue float64
	if err := json.Unmarshal(data, &floatValue); err == nil {
		// Convert float to string with 2 decimal places
		*fa = FlexibleAmount(fmt.Sprintf("%.2f", floatValue))
		return nil
	}

	// If both fail, return the original error
	return fmt.Errorf("amount must be either string or number, got %s", string(data))
}

// Transaction represents the formatted response structure for client
type Transaction struct {
	// Base fields
	Amount          string  `json:"amount"`
	Status          string  `json:"status"`
	Phone           string  `json:"phone"`
	Email           string  `json:"email"`
	Name            *string `json:"name,omitempty"`
	ProductName     string  `json:"product_name"`
	TransactionID   string  `json:"transaction_id"`
	TransactionDate string  `json:"transaction_date"`
	Type            string  `json:"type,omitempty"`
	TotalAmount     float64 `json:"total_amount,omitempty"`
	Commission      float64 `json:"commission,omitempty"`
	UniqueElement   string  `json:"unique_element,omitempty"`
	PurchasedCode   string  `json:"purchased_code,omitempty"`

	// Platform and method info
	Channel  string `json:"channel,omitempty"`
	Platform string `json:"platform,omitempty"`
	Method   string `json:"method,omitempty"`

	// Service-specific fields
	UnitPrice           string      `json:"unit_price,omitempty"`
	Quantity            int         `json:"quantity,omitempty"`
	ServiceVerification interface{} `json:"service_verification,omitempty"`
	ConvinienceFee      float64     `json:"convinience_fee,omitempty"`

	// Cable TV specific
	CustomerID *int   `json:"customer_id,omitempty"`
	IsApi      *int   `json:"is_api,omitempty"`
	UpdatedAt  string `json:"updated_at,omitempty"`
	CreatedAt  string `json:"created_at,omitempty"`
	ID         *int   `json:"id,omitempty"`

	// Electricity specific
	MainToken             string   `json:"main_token,omitempty"`
	MainTokenDescription  string   `json:"main_token_description,omitempty"`
	MainTokenUnits        float64  `json:"main_token_units,omitempty"`
	MainTokenTax          float64  `json:"main_token_tax,omitempty"`
	MainTokenAmount       float64  `json:"main_token_amount,omitempty"`
	BonusToken            string   `json:"bonus_token,omitempty"`
	BonusTokenDescription string   `json:"bonus_token_description,omitempty"`
	BonusTokenUnits       float64  `json:"bonus_token_units,omitempty"`
	BonusTokenTax         *float64 `json:"bonus_token_tax,omitempty"`
	BonusTokenAmount      *float64 `json:"bonus_token_amount,omitempty"`
	TariffIndex           string   `json:"tariff_index,omitempty"`
	DebtDescription       string   `json:"debt_description,omitempty"`

	// Postpaid electricity specific
	UtilityName       string  `json:"utility_name,omitempty"`
	ExchangeReference string  `json:"exchange_reference,omitempty"`
	Balance           *string `json:"balance,omitempty"`
}

// ApiResponse represents the raw API response structure
type ApiResponse struct {
	Code                string         `json:"code"`
	ResponseDescription string         `json:"response_description,omitempty"`
	RequestID           string         `json:"requestId,omitempty"`
	Amount              FlexibleAmount `json:"amount,omitempty"`
	TransactionDate     string         `json:"transaction_date,omitempty"`
	PurchasedCode       string         `json:"purchased_code,omitempty"`

	// Electricity specific root-level fields
	MainToken             string  `json:"mainToken,omitempty"`
	MainTokenDescription  string  `json:"mainTokenDescription,omitempty"`
	MainTokenUnits        float64 `json:"mainTokenUnits,omitempty"`
	MainTokenTax          float64 `json:"mainTokenTax,omitempty"`
	MainsTokenAmount      float64 `json:"mainsTokenAmount,omitempty"`
	BonusToken            string  `json:"bonusToken,omitempty"`
	BonusTokenDescription string  `json:"bonusTokenDescription,omitempty"`
	BonusTokenUnits       float64 `json:"bonusTokenUnits,omitempty"`
	TariffIndex           string  `json:"tariffIndex,omitempty"`
	DebtDescription       string  `json:"debtDescription,omitempty"`
	UtilityName           string  `json:"utilityName,omitempty"`
	ExchangeReference     string  `json:"exchangeReference,omitempty"`
	Balance               *string `json:"balance,omitempty"`

	Content struct {
		Transactions struct {
			Status              string         `json:"status,omitempty"`
			ProductName         string         `json:"product_name,omitempty"`
			UniqueElement       string         `json:"unique_element,omitempty"`
			UnitPrice           string         `json:"unit_price,omitempty"`
			Quantity            int            `json:"quantity,omitempty"`
			ServiceVerification interface{}    `json:"service_verification,omitempty"`
			Channel             string         `json:"channel,omitempty"`
			Commission          float64        `json:"commission,omitempty"`
			TotalAmount         float64        `json:"total_amount,omitempty"`
			Discount            interface{}    `json:"discount,omitempty"`
			Type                string         `json:"type,omitempty"`
			Email               string         `json:"email,omitempty"`
			Phone               string         `json:"phone"`
			Name                interface{}    `json:"name,omitempty"`
			ConvinienceFee      FlexibleAmount `json:"convinience_fee,omitempty"`
			Amount              string         `json:"amount,omitempty"`
			Platform            string         `json:"platform,omitempty"`
			Method              string         `json:"method,omitempty"`
			TransactionID       string         `json:"transactionId,omitempty"`

			// Cable TV specific fields
			CustomerID *int   `json:"customer_id,omitempty"`
			IsApi      *int   `json:"is_api,omitempty"`
			UpdatedAt  string `json:"updated_at,omitempty"`
			CreatedAt  string `json:"created_at,omitempty"`
			ID         *int   `json:"id,omitempty"`
		} `json:"transactions"`
	} `json:"content"`
}

func FormatResponse(apiResp []byte, serviceType string) (*Transaction, error) {
	log.Println("Raw API Response:", string(apiResp))

	var response ApiResponse
	if err := json.Unmarshal(apiResp, &response); err != nil {
		return nil, err
	}

	// Handle transaction date formatting
	formattedDate := "N/A"
	if response.TransactionDate != "" {
		parsedDate, err := time.Parse(time.RFC3339Nano, response.TransactionDate)
		if err == nil {
			formattedDate = parsedDate.Format("Jan 2, 2006")
		}
	}

	// Convert ConvinienceFee from FlexibleAmount to float64
	var convinienceFee float64 = 0.0 // Default to 0.0 if empty
	if response.Content.Transactions.ConvinienceFee != "" {
		parsedFee, err := strconv.ParseFloat(string(response.Content.Transactions.ConvinienceFee), 64)
		if err == nil {
			convinienceFee = parsedFee
		} else {
			log.Println("Error parsing ConvinienceFee:", err)
		}
	}

	// Create base transaction with common fields
	transaction := &Transaction{
		Amount:          response.Content.Transactions.Amount,
		Status:          response.Content.Transactions.Status,
		Phone:           response.Content.Transactions.Phone,
		Email:           response.Content.Transactions.Email,
		ProductName:     response.Content.Transactions.ProductName,
		TransactionID:   response.Content.Transactions.TransactionID,
		TransactionDate: formattedDate,
		Type:            response.Content.Transactions.Type,
		TotalAmount:     response.Content.Transactions.TotalAmount,
		Commission:      response.Content.Transactions.Commission,
		UniqueElement:   response.Content.Transactions.UniqueElement,
		PurchasedCode:   response.PurchasedCode,
		Channel:         response.Content.Transactions.Channel,
		Platform:        response.Content.Transactions.Platform,
		Method:          response.Content.Transactions.Method,
		UnitPrice:       response.Content.Transactions.UnitPrice,
		Quantity:        response.Content.Transactions.Quantity,
		ConvinienceFee:  convinienceFee,
	}

	// Add service-specific fields based on service type
	switch serviceType {
	case "electricity-bill":
		transaction.MainToken = response.MainToken
		transaction.MainTokenDescription = response.MainTokenDescription
		transaction.MainTokenUnits = response.MainTokenUnits
		transaction.MainTokenTax = response.MainTokenTax
		transaction.MainTokenAmount = response.MainsTokenAmount
		transaction.BonusToken = response.BonusToken
		transaction.BonusTokenDescription = response.BonusTokenDescription
		transaction.BonusTokenUnits = response.BonusTokenUnits
		transaction.TariffIndex = response.TariffIndex
		transaction.DebtDescription = response.DebtDescription
		transaction.UtilityName = response.UtilityName
		transaction.ExchangeReference = response.ExchangeReference
		transaction.Balance = response.Balance

	case "cable-tv":
		transaction.CustomerID = response.Content.Transactions.CustomerID
		transaction.IsApi = response.Content.Transactions.IsApi
		transaction.UpdatedAt = response.Content.Transactions.UpdatedAt
		transaction.CreatedAt = response.Content.Transactions.CreatedAt
		transaction.ID = response.Content.Transactions.ID
	}

	// Handle name field
	if response.Content.Transactions.Name != nil {
		if nameStr, ok := response.Content.Transactions.Name.(string); ok {
			transaction.Name = &nameStr
		}
	}

	return transaction, nil
}
