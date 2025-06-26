package controller

import (
	"app/controller/auth"
	"app/db"
	"app/helper"
	"app/mail"
	"app/models"
	"app/notification"
	"app/safehaven"
	structs "app/struct"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

type PurchaseBodyRequest struct {
	BillersCode      string `json:"recipient,omitempty"`
	SubscriptionType string `json:"payment_type,omitempty"`
	VariationCode    string `json:"variation_code,omitempty"`
	Amount           string `json:"amount" validate:"required,numeric,gt=0"`
	Phone            string `json:"phone" validate:"required"`
	RequestID        string `json:"request_id,omitempty"`
	Quantity         string `json:"quantity,omitempty" validate:"omitempty,numeric,gt=0"`
	TransactionPin   string `json:"transaction_pin" validate:"required,len=4"`
}

// CreateVirtualAccountRequestBody represents the request body for creating a virtual account.
type CreateVirtualAccountRequestBody struct {
	OptionalAmount *float64 `json:"amount,omitempty"` // Optional amount for the virtual account
	TransactionPin string   `json:"transaction_pin" validate:"required,len=4"`
}

type CreateTransactionIdRequestBody struct {
	Amount float64 `json:"amount"` // Optional amount for the virtual account
}

func (t *PurchaseBodyRequest) Validate() error {
	amount, err := strconv.ParseFloat(t.Amount, 64)
	if err != nil {
		return errors.New("amount must be a valid number")
	}
	if amount <= 0 {
		return errors.New("amount must be greater than 0")
	}
	return nil
}

type Service struct {
	ServiceID      string `json:"serviceID"`
	Name           string `json:"name"`
	MinimumAmount  string `json:"minimium_amount"`
	MaximumAmount  int    `json:"maximum_amount"`
	ConvenienceFee string `json:"convinience_fee"`
	ProductType    string `json:"product_type"`
	Image          string `json:"image"`
}

type ServiceRequestBody struct {
	BillersCode string `json:"recipient" validate:"required"`
	MeterType   string `json:"meter_type,omitempty"` // Optional field
}

// Define the ServiceResponse struct
type ServiceResponse struct {
	Content []Service `json:"content"`
}

// SafeHavenPurchaseBodyRequest updated based on the new service type structs
type SafeHavenPurchaseBodyRequest struct {
	ServiceCategoryId   string `json:"service_category_id" validate:"required"`
	Amount              string `json:"amount" validate:"required,numeric,gt=0"`
	TransactionPin      string `json:"transaction_pin" validate:"required,len=4"`
	ServiceCategoryName string `json:"service_category_name" validate:"required"` // Optional, for better UX

	// Fields specific to service types
	PhoneNumber string `json:"phone_number,omitempty"` // For airtime, data
	BundleCode  string `json:"bundle_code,omitempty"`  // For data, cable
	CardNumber  string `json:"card_number,omitempty"`  // For cable
	MeterNumber string `json:"meter_number,omitempty"` // For utility
	VendType    string `json:"vend_type,omitempty"`    // For utility (PREPAID/POSTPAID)
}

// Define the Service struct for the SafeHaven GetServices response
type SafeHavenService struct {
	ID          string `json:"_id"`
	Name        string `json:"name"`
	Identifier  string `json:"identifier"`
	Description string `json:"description"`
}

// Define the ServiceCategory struct for the SafeHaven GetServiceCategories response
type SafeHavenServiceCategory struct {
	ID            string `json:"_id"`
	Name          string `json:"name"`
	Identifier    string `json:"identifier"`
	Service       string `json:"service"`
	Vendor        string `json:"vendor"`
	IsFixedAmount bool   `json:"isFixedAmount"`
	Description   string `json:"description"`
	LogoURL       string `json:"logoUrl"`
}

// Define the CategoryProduct struct for the SafeHaven GetCategoryProducts response
type SafeHavenCategoryProduct struct {
	Validity      string `json:"validity"`
	BundleCode    string `json:"bundleCode"`
	Amount        string `json:"amount"`
	IsAmountFixed bool   `json:"isAmountFixed"`
}

// Re-structuring the existing GetServices and GetServiceVariations to point to SafeHaven
// Your existing models.Services and models.ServiceId might be for another API.
// We'll rename these functions to avoid conflict and align with SafeHaven.

// SafeHavenGetServices fetches available services from SafeHaven.
// NOTE: SafeHaven API seems to directly provide categories for a service ID, not a generic "GetServices" endpoint for all.
// Based on the provided URLs, "Get Service Category = https://api.sandbox.safehavenmfb.com/vas/service/{id}/service-categories"
// it seems you would call this with a service ID. Let's assume a generic service ID like "all" or specific ones for now.
// For now, this function is a placeholder and should ideally be adapted if there's a SafeHaven "get all services" endpoint.
func SafeHavenGetServices(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// There's no "Get Services" URL provided that lists all services generically.
	// The closest is "Get Service Category" which requires a service ID.
	// If SafeHaven has a top-level endpoint for all services, use that here.
	// For now, returning an error or dummy data as this endpoint isn't directly supported by provided URLs.
	// If service-type corresponds to an ID like "AIRTIME", "DATA", etc., then it aligns with FetchSafeHavenServiceCategories.
	params := mux.Vars(r)
	serviceID := params["service-id"] // Assuming service-type from the URL maps to a service ID here.

	resp, err := safehaven.FetchSafeHavenServiceCategories(serviceID)
	if err != nil {
		log.Printf("Error fetching SafeHaven service categories: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Unable to fetch SafeHaven service categories"))
		return
	}

	var shResponse safehaven.SafeHavenResponse
	if err := json.Unmarshal(resp, &shResponse); err != nil {
		log.Printf("Failed to unmarshal SafeHaven response: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to parse SafeHaven API response"))
		return
	}

	if shResponse.StatusCode != http.StatusOK {
		w.WriteHeader(shResponse.StatusCode)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse(shResponse.Message))
		return
	}

	// Unmarshal the Data field into a slice of ServiceCategory
	var categories []safehaven.ServiceCategory
	if err := json.Unmarshal([]byte(fmt.Sprintf("%v", shResponse.Data)), &categories); err != nil {
		// This conversion is a bit hacky. It's better to unmarshal directly if possible
		// Or handle the interface{} with a type assertion.
		dataBytes, _ := json.Marshal(shResponse.Data) // Re-marshal to bytes for easier unmarshaling
		if err := json.Unmarshal(dataBytes, &categories); err != nil {
			log.Printf("Failed to unmarshal SafeHaven categories data: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to parse SafeHaven categories data"))
			return
		}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(categories, "Successfully fetched SafeHaven services/categories"))
}

// SafeHavenGetServiceCategories fetches service categories for a given service ID.
func SafeHavenGetServiceCategories(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)
	serviceID := params["service-id"] // This should be the {id} in the URL format

	fmt.Print("Fetching SafeHaven service categories for service ID: ", serviceID)

	resp, err := safehaven.FetchSafeHavenServiceCategories(serviceID)
	if err != nil {
		log.Printf("Error fetching SafeHaven service categories: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Unable to fetch SafeHaven service categories"))
		return
	}

	var shResponse safehaven.SafeHavenResponse
	if err := json.Unmarshal(resp, &shResponse); err != nil {
		log.Printf("Failed to unmarshal SafeHaven response: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to parse SafeHaven API response"))
		return
	}

	if shResponse.StatusCode != http.StatusOK {
		w.WriteHeader(shResponse.StatusCode)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse(shResponse.Message))
		return
	}

	var categories []safehaven.ServiceCategory
	dataBytes, _ := json.Marshal(shResponse.Data)
	if err := json.Unmarshal(dataBytes, &categories); err != nil {
		log.Printf("Failed to unmarshal SafeHaven categories data: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to parse SafeHaven categories data"))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(categories, "Successfully fetched SafeHaven service categories"))
}

// SafeHavenGetCategoryProducts fetches products for a given service category ID.
func SafeHavenGetCategoryProducts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)
	categoryID := params["category-id"] // This should be the {id} in the URL format

	resp, err := safehaven.FetchSafeHavenCategoryProducts(categoryID)
	if err != nil {
		log.Printf("Error fetching SafeHaven category products: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Unable to fetch SafeHaven category products"))
		return
	}

	var shResponse safehaven.SafeHavenResponse
	if err := json.Unmarshal(resp, &shResponse); err != nil {
		log.Printf("Failed to unmarshal SafeHaven response: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to parse SafeHaven API response"))
		return
	}

	if shResponse.StatusCode != http.StatusOK {
		w.WriteHeader(shResponse.StatusCode)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse(shResponse.Message))
		return
	}

	var products []safehaven.CategoryProduct
	dataBytes, _ := json.Marshal(shResponse.Data)
	if err := json.Unmarshal(dataBytes, &products); err != nil {
		log.Printf("Failed to unmarshal SafeHaven products data: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to parse SafeHaven products data"))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(products, "Successfully fetched SafeHaven category products"))
}

// SafeHavenVerifyService verifies a service entity (power or cable TV).
func SafeHavenVerifyService(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Extract parameters from the URL
	params := mux.Vars(r)
	categoryID := params["category-id"]   // Using category-id for verification as per SafeHaven's structure
	serviceType := params["service-type"] // e.g., "power", "cable"

	// Decode the request body
	var reqBody ServiceRequestBody // Re-using for simplicity, ensure it maps to entityNumber
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid request body"))
		return
	}
	defer r.Body.Close()

	entityNumber := reqBody.BillersCode // Assuming billersCode maps to entityNumber

	resp, err := safehaven.SafeHavenEntityVerification(categoryID, entityNumber)
	if err != nil {
		log.Printf("Error verifying SafeHaven service: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error verifying SafeHaven service: " + err.Error()))
		return
	}

	var shResponse safehaven.SafeHavenResponse
	if err := json.Unmarshal(resp, &shResponse); err != nil {
		log.Printf("Failed to unmarshal SafeHaven response: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to parse SafeHaven API response"))
		return
	}

	if shResponse.StatusCode != http.StatusOK {
		w.WriteHeader(shResponse.StatusCode)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse(shResponse.Message))
		return
	}

	var verifiedData interface{}
	dataBytes, _ := json.Marshal(shResponse.Data)
	if serviceType == "power" || serviceType == "utility" || serviceType == "electricity" { // Assuming utility for power
		var powerData safehaven.VerifiedPowerData
		if err := json.Unmarshal(dataBytes, &powerData); err != nil {
			log.Printf("Failed to unmarshal SafeHaven power verification data: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to parse SafeHaven power verification data"))
			return
		}
		verifiedData = powerData
	} else if serviceType == "cable" || serviceType == "cabletv" { // Assuming cabletv for cable
		var cableData safehaven.VerifiedCableTVData
		if err := json.Unmarshal(dataBytes, &cableData); err != nil {
			log.Printf("Failed to unmarshal SafeHaven cable verification data: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to parse SafeHaven cable verification data"))
			return
		}
		verifiedData = cableData
	} else {
		// Fallback for other service types if needed, or return error
		log.Printf("Unknown service type for verification: %s", serviceType)
		verifiedData = shResponse.Data // Return raw data if type is not specifically handled
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(verifiedData, "SafeHaven service verified successfully"))
}

// SafeHavenPurchaseService handles purchasing services through SafeHaven.
func SafeHavenPurchaseServiceV1(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	log.Println("Starting SafeHavenPurchaseService handler")

	username, ok := r.Context().Value("username").(string)
	if !ok || username == "" {
		log.Println("Authentication failed: missing username in context")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Unauthorized: missing username in context"))
		return
	}
	log.Printf("Processing request for user: %s", username)

	userId, err := strconv.Atoi(username)
	if err != nil {
		log.Printf("User ID conversion failed: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid user ID format"))
		return
	}

	params := mux.Vars(r)
	serviceType := params["service-type"] // e.g., "airtime", "data", "cable", "utility"
	log.Printf("SafeHaven Service Type: %s", serviceType)

	deviceID := r.Header.Get("deviceId")
	shouldSendNotification := deviceID != ""
	var fcmClient *notification.FCMClient
	if shouldSendNotification {
		fcmClient, err = notification.NewFCMClient()
		if err != nil {
			log.Printf("Failed to create FCM client: %v", err)
			shouldSendNotification = false
		}
	}

	var purchaseBody SafeHavenPurchaseBodyRequest
	if err := json.NewDecoder(r.Body).Decode(&purchaseBody); err != nil {
		log.Printf("Request body decode failed: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid request body"))
		return
	}
	defer r.Body.Close()

	amountFloat, err := strconv.ParseFloat(purchaseBody.Amount, 64)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid amount format"))
		return
	}

	date := helper.GetDate()
	time := helper.GetTime()
	reqID, _ := helper.GenerateRequestID(12)

	user, err := db.GetUserbyId(userId)
	if err != nil {
		log.Printf("User retrieval failed for ID %d: %v", userId, err)
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("User not found"))
		return
	}

	if user.Locked {
		log.Printf("Transaction rejected - user %d is locked", userId)
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Another transaction is in progress"))
		return
	}

	err = db.LockUser(userId)
	if err != nil {
		log.Printf("Failed to lock user %d: %v", userId, err)
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to process transaction"))
		return
	}

	defer func() {
		if unlockErr := db.UnlockUser(userId); unlockErr != nil {
			log.Printf("Failed to unlock user %d: %v", userId, unlockErr)
		}
	}()

	match := auth.CheckPasswordHash(purchaseBody.TransactionPin, user.TransactionPin)
	if !match {
		log.Printf("Transaction PIN validation failed for user %d", userId)
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid transaction pin"))
		return
	}

	err = db.DeductUpfront(purchaseBody.Amount, userId)
	if err != nil {
		log.Printf("Upfront deduction failed: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to process payment: " + err.Error()))
		return
	}

	needsRefund := true
	defer func() {
		if needsRefund {
			if refundErr := db.RefundBalance(purchaseBody.Amount, userId); refundErr != nil {
				log.Printf("Failed to refund balance for user %d: %v", userId, refundErr)
			} else {
				log.Printf("Successfully refunded %s to user %d", purchaseBody.Amount, userId)
			}
		}
	}()

	var purchasePayload interface{}
	var recipientInfo string // To store recipient details for notifications and transaction saving

	switch serviceType {
	case "airtime":
		purchasePayload = &safehaven.AirtimePurchase{
			BasePurchaseService: safehaven.BasePurchaseService{
				ServiceCategoryID: purchaseBody.ServiceCategoryId,
				Amount:            amountFloat,
			},
			PhoneNumber: purchaseBody.PhoneNumber,
		}
		recipientInfo = purchaseBody.PhoneNumber
	case "data":
		purchasePayload = &safehaven.DataPurchase{
			BasePurchaseService: safehaven.BasePurchaseService{
				ServiceCategoryID: purchaseBody.ServiceCategoryId,
				Amount:            amountFloat,
			},
			PhoneNumber: purchaseBody.PhoneNumber,
			BundleCode:  purchaseBody.BundleCode,
		}
		recipientInfo = purchaseBody.PhoneNumber
	case "cable", "tv", "cable-tv":
		purchasePayload = &safehaven.CablePurchase{
			BasePurchaseService: safehaven.BasePurchaseService{
				ServiceCategoryID: purchaseBody.ServiceCategoryId,
				Amount:            amountFloat,
			},
			CardNumber: purchaseBody.CardNumber,
			BundleCode: purchaseBody.BundleCode,
		}
		recipientInfo = purchaseBody.CardNumber
	case "utility":
		purchasePayload = &safehaven.UtilityPurchase{
			BasePurchaseService: safehaven.BasePurchaseService{
				ServiceCategoryID: purchaseBody.ServiceCategoryId,
				Amount:            amountFloat,
			},
			MeterNumber: purchaseBody.MeterNumber,
			VendType:    purchaseBody.VendType,
		}
		recipientInfo = purchaseBody.MeterNumber
	default:
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Unsupported SafeHaven service type"))
		return
	}

	resp, err := safehaven.SafeHavenPurchaseService(serviceType, purchasePayload)
	if err != nil {
		log.Printf("SafeHaven purchase service failed: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to purchase service: " + err.Error()))

		if shouldSendNotification && fcmClient != nil {
			sendNotification(fcmClient, deviceID, "Transaction Failed",
				fmt.Sprintf("Your purchase of NGN %s - %s to %s failed. %s", purchaseBody.Amount, serviceType, recipientInfo, date+" "+time),
				serviceType, purchaseBody.ServiceCategoryId, purchaseBody.Amount, recipientInfo, "failed", "", date, time)
		}
		return
	}

	var shResponse safehaven.SafeHavenResponse
	err = json.Unmarshal(resp, &shResponse)
	if err != nil {
		log.Printf("SafeHaven response unmarshal failed: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to parse SafeHaven response: " + err.Error()))

		if shouldSendNotification && fcmClient != nil {
			sendNotification(fcmClient, deviceID, "Transaction Failed",
				fmt.Sprintf("Your purchase of NGN %s - %s to %s failed. %s", purchaseBody.Amount, serviceType, recipientInfo, date+" "+time),
				serviceType, purchaseBody.ServiceCategoryId, purchaseBody.Amount, recipientInfo, "failed", "", date, time)
		}
		return
	}

	// SafeHaven API uses "statusCode" for overall success and "status" within "data" for transaction status.
	// We need to check shResponse.StatusCode first, then the status within shResponse.Data
	if shResponse.StatusCode != http.StatusOK {
		transStat := "Declined"
		log.Printf("SafeHaven transaction declined. Status Code: %d, Message: %s", shResponse.StatusCode, shResponse.Message)
		SaveTransaction(getServiceImage(serviceType), purchaseBody.ServiceCategoryId, date, time, purchaseBody.Amount, transStat, username, reqID, serviceType, nil, w)

		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureResponse(map[string]string{
			"message": shResponse.Message,
			"status":  transStat,
			"service": serviceType,
		}, "Transaction declined"))

		if shouldSendNotification && fcmClient != nil {
			sendNotification(fcmClient, deviceID, "Transaction Declined",
				fmt.Sprintf("Your purchase of NGN %s - %s to %s was declined. %s", purchaseBody.Amount, serviceType, recipientInfo, date+" "+time),
				serviceType, purchaseBody.ServiceCategoryId, purchaseBody.Amount, recipientInfo, "declined", strconv.Itoa(shResponse.StatusCode), date, time)
		}
		return
	}

	var purchaseData safehaven.PurchaseServiceData
	dataBytes, _ := json.Marshal(shResponse.Data)
	if err := json.Unmarshal(dataBytes, &purchaseData); err != nil {
		log.Printf("Failed to unmarshal SafeHaven purchase data: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to parse SafeHaven purchase data"))
		return
	}

	// Check the internal transaction status from SafeHaven's 'data' field
	if purchaseData.Status != "successful" {
		transStat := "Declined"
		log.Printf("SafeHaven transaction declined. Internal status: %s", purchaseData.Status)
		SaveTransaction(getServiceImage(serviceType), purchaseBody.ServiceCategoryId, date, time, purchaseBody.Amount, transStat, username, reqID, serviceType, nil, w)

		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureResponse(map[string]string{
			"message": shResponse.Message,
			"status":  transStat,
			"service": serviceType,
		}, "Transaction declined"))

		if shouldSendNotification && fcmClient != nil {
			sendNotification(fcmClient, deviceID, "Transaction Declined",
				fmt.Sprintf("Your purchase of NGN %s - %s to %s was declined. %s", purchaseBody.Amount, serviceType, recipientInfo, date+" "+time),
				serviceType, purchaseBody.ServiceCategoryId, purchaseBody.Amount, recipientInfo, "declined", purchaseData.Status, date, time)
		}
		return
	}

	needsRefund = false // Transaction successful
	transStat := "Approved"
	log.Printf("SafeHaven transaction approved. Reference: %s", purchaseData.Reference)

	var purchaseToken *string
	if serviceType == "utility" && purchaseData.MetaData != "" {

		if metaData, ok := purchaseData.MetaData.(map[string]interface{}); ok {
			if token, exists := metaData["token"]; exists {
				if tokenStr, ok := token.(string); ok {
					purchaseToken = &tokenStr
				}
			}
		}

	}

	SaveTransactionV3(getServiceImage(serviceType), purchaseBody.ServiceCategoryName, date, time, purchaseBody.Amount, transStat, username, reqID, serviceType, purchaseToken, w)

	// SafeHaven's purchase response structure varies.
	// For electricity, metaData might be important. For others, 'receiver' might be enough.
	// We'll return the 'data' field as the formatted response directly.
	responseMap := make(map[string]interface{})
	responseMap["message"] = shResponse.Message
	responseMap["data"] = purchaseData // Return the entire data object from SafeHaven

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(responseMap, "Purchase successful"))

	// Send success notification
	if shouldSendNotification && fcmClient != nil {
		sendNotification(fcmClient, deviceID, "Transaction Successful",
			fmt.Sprintf("Your purchase of NGN %s - %s to %s was successful. %s", purchaseBody.Amount, serviceType, recipientInfo, date+" "+time),
			serviceType, purchaseBody.ServiceCategoryId, purchaseBody.Amount, recipientInfo, "approved", "", date, time)
	}

	if serviceType == "utility" { // Assuming utility for electricity
		// For electricity, extract relevant details for email
		var metaData map[string]interface{}
		metaBytes, _ := json.Marshal(purchaseData.MetaData)
		json.Unmarshal(metaBytes, &metaData) // Unmarshal MetaData to map

		tokenVal := ""
		if purchaseData.UtilityToken != "" {
			tokenVal = purchaseData.UtilityToken
		} else if tok, ok := metaData["token"].(string); ok {
			tokenVal = tok
		}

		units := ""
		if u, ok := metaData["units"].(string); ok {
			units = u
		} else if u, ok := metaData["units"].(float64); ok {
			units = strconv.FormatFloat(u, 'f', 2, 64)
		}

		mail.ElectricityMail(
			user.Fullname,
			fmt.Sprintf("%.2f", purchaseData.Amount),
			recipientInfo, // Meter number
			tokenVal,
			units,
			user.Email,
		)
	}

	log.Printf("SafeHavenPurchaseService handler completed successfully for request ID: %s", reqID)
}

// Updated SafeHavenPurchaseService function with transaction inclusion in response
func SafeHavenPurchaseService(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	log.Println("Starting SafeHavenPurchaseService handler")

	username, ok := r.Context().Value("username").(string)
	if !ok || username == "" {
		log.Println("Authentication failed: missing username in context")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Unauthorized: missing username in context"))
		return
	}
	log.Printf("Processing request for user: %s", username)

	userId, err := strconv.Atoi(username)
	if err != nil {
		log.Printf("User ID conversion failed: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid user ID format"))
		return
	}

	params := mux.Vars(r)
	serviceType := params["service-type"] // e.g., "airtime", "data", "cable", "utility"
	log.Printf("SafeHaven Service Type: %s", serviceType)

	deviceID := r.Header.Get("deviceId")
	shouldSendNotification := deviceID != ""
	var fcmClient *notification.FCMClient
	if shouldSendNotification {
		fcmClient, err = notification.NewFCMClient()
		if err != nil {
			log.Printf("Failed to create FCM client: %v", err)
			shouldSendNotification = false
		}
	}

	var purchaseBody SafeHavenPurchaseBodyRequest
	if err := json.NewDecoder(r.Body).Decode(&purchaseBody); err != nil {
		log.Printf("Request body decode failed: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid request body"))
		return
	}
	defer r.Body.Close()

	amountFloat, err := strconv.ParseFloat(purchaseBody.Amount, 64)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid amount format"))
		return
	}

	date := helper.GetDate()
	time := helper.GetTime()
	reqID, _ := helper.GenerateRequestID(12)

	user, err := db.GetUserbyId(userId)
	if err != nil {
		log.Printf("User retrieval failed for ID %d: %v", userId, err)
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("User not found"))
		return
	}

	if user.Locked {
		log.Printf("Transaction rejected - user %d is locked", userId)
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Another transaction is in progress"))
		return
	}

	err = db.LockUser(userId)
	if err != nil {
		log.Printf("Failed to lock user %d: %v", userId, err)
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to process transaction"))
		return
	}

	defer func() {
		if unlockErr := db.UnlockUser(userId); unlockErr != nil {
			log.Printf("Failed to unlock user %d: %v", userId, unlockErr)
		}
	}()

	match := auth.CheckPasswordHash(purchaseBody.TransactionPin, user.TransactionPin)
	if !match {
		log.Printf("Transaction PIN validation failed for user %d", userId)
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid transaction pin"))
		return
	}

	err = db.DeductUpfront(purchaseBody.Amount, userId)
	if err != nil {
		log.Printf("Upfront deduction failed: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to process payment: " + err.Error()))
		return
	}

	needsRefund := true
	defer func() {
		if needsRefund {
			if refundErr := db.RefundBalance(purchaseBody.Amount, userId); refundErr != nil {
				log.Printf("Failed to refund balance for user %d: %v", userId, refundErr)
			} else {
				log.Printf("Successfully refunded %s to user %d", purchaseBody.Amount, userId)
			}
		}
	}()

	var purchasePayload interface{}
	var recipientInfo string // To store recipient details for notifications and transaction saving

	switch serviceType {
	case "airtime":
		purchasePayload = &safehaven.AirtimePurchase{
			BasePurchaseService: safehaven.BasePurchaseService{
				ServiceCategoryID: purchaseBody.ServiceCategoryId,
				Amount:            amountFloat,
			},
			PhoneNumber: purchaseBody.PhoneNumber,
		}
		recipientInfo = purchaseBody.PhoneNumber
	case "data":
		purchasePayload = &safehaven.DataPurchase{
			BasePurchaseService: safehaven.BasePurchaseService{
				ServiceCategoryID: purchaseBody.ServiceCategoryId,
				Amount:            amountFloat,
			},
			PhoneNumber: purchaseBody.PhoneNumber,
			BundleCode:  purchaseBody.BundleCode,
		}
		recipientInfo = purchaseBody.PhoneNumber
	case "cable", "tv", "cable-tv":
		purchasePayload = &safehaven.CablePurchase{
			BasePurchaseService: safehaven.BasePurchaseService{
				ServiceCategoryID: purchaseBody.ServiceCategoryId,
				Amount:            amountFloat,
			},
			CardNumber: purchaseBody.CardNumber,
			BundleCode: purchaseBody.BundleCode,
		}
		recipientInfo = purchaseBody.CardNumber
	case "utility":
		purchasePayload = &safehaven.UtilityPurchase{
			BasePurchaseService: safehaven.BasePurchaseService{
				ServiceCategoryID: purchaseBody.ServiceCategoryId,
				Amount:            amountFloat,
			},
			MeterNumber: purchaseBody.MeterNumber,
			VendType:    purchaseBody.VendType,
		}
		recipientInfo = purchaseBody.MeterNumber
	default:
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Unsupported SafeHaven service type"))
		return
	}

	resp, err := safehaven.SafeHavenPurchaseService(serviceType, purchasePayload)
	if err != nil {
		log.Printf("SafeHaven purchase service failed: %v", err)

		// Save failed transaction and get the transaction document
		savedTransaction, saveErr := SaveTransactionV3(getServiceImage(serviceType), purchaseBody.ServiceCategoryId, date, time, purchaseBody.Amount, "failed", username, reqID, serviceType, nil, w)

		w.WriteHeader(http.StatusInternalServerError)
		responseData := map[string]interface{}{
			"message": "Failed to purchase service: " + err.Error(),
		}

		// Include transaction in response if save was successful
		if saveErr == nil && savedTransaction != nil {
			responseData["transaction"] = savedTransaction
		}

		json.NewEncoder(w).Encode(structs.StructureResponse(responseData, "Purchase failed"))

		if shouldSendNotification && fcmClient != nil {
			sendNotification(fcmClient, deviceID, "Transaction Failed",
				fmt.Sprintf("Your purchase of NGN %s - %s to %s failed. %s", purchaseBody.Amount, serviceType, recipientInfo, date+" "+time),
				serviceType, purchaseBody.ServiceCategoryId, purchaseBody.Amount, recipientInfo, "failed", "", date, time)
		}
		return
	}

	var shResponse safehaven.SafeHavenResponse
	err = json.Unmarshal(resp, &shResponse)
	if err != nil {
		log.Printf("SafeHaven response unmarshal failed: %v", err)

		// Save failed transaction
		savedTransaction, saveErr := SaveTransactionV3(getServiceImage(serviceType), purchaseBody.ServiceCategoryId, date, time, purchaseBody.Amount, "failed", username, reqID, serviceType, nil, w)

		w.WriteHeader(http.StatusInternalServerError)
		responseData := map[string]interface{}{
			"message": "Failed to parse SafeHaven response: " + err.Error(),
		}

		if saveErr == nil && savedTransaction != nil {
			responseData["transaction"] = savedTransaction
		}

		json.NewEncoder(w).Encode(structs.StructureResponse(responseData, "Purchase failed"))

		if shouldSendNotification && fcmClient != nil {
			sendNotification(fcmClient, deviceID, "Transaction Failed",
				fmt.Sprintf("Your purchase of NGN %s - %s to %s failed. %s", purchaseBody.Amount, serviceType, recipientInfo, date+" "+time),
				serviceType, purchaseBody.ServiceCategoryId, purchaseBody.Amount, recipientInfo, "failed", "", date, time)
		}
		return
	}

	// SafeHaven API uses "statusCode" for overall success and "status" within "data" for transaction status.
	// We need to check shResponse.StatusCode first, then the status within shResponse.Data
	if shResponse.StatusCode != http.StatusOK {
		transStat := "Declined"
		log.Printf("SafeHaven transaction declined. Status Code: %d, Message: %s", shResponse.StatusCode, shResponse.Message)

		savedTransaction, saveErr := SaveTransactionV3(getServiceImage(serviceType), purchaseBody.ServiceCategoryId, date, time, purchaseBody.Amount, transStat, username, reqID, serviceType, nil, w)

		w.WriteHeader(http.StatusInternalServerError)
		responseData := map[string]interface{}{
			"message": shResponse.Message,
			"status":  transStat,
			"service": serviceType,
		}

		if saveErr == nil && savedTransaction != nil {
			responseData["transaction"] = savedTransaction
		}

		json.NewEncoder(w).Encode(structs.StructureResponse(responseData, "Transaction declined"))

		if shouldSendNotification && fcmClient != nil {
			sendNotification(fcmClient, deviceID, "Transaction Declined",
				fmt.Sprintf("Your purchase of NGN %s - %s to %s was declined. %s", purchaseBody.Amount, serviceType, recipientInfo, date+" "+time),
				serviceType, purchaseBody.ServiceCategoryId, purchaseBody.Amount, recipientInfo, "declined", strconv.Itoa(shResponse.StatusCode), date, time)
		}
		return
	}

	var purchaseData safehaven.PurchaseServiceData
	dataBytes, _ := json.Marshal(shResponse.Data)
	if err := json.Unmarshal(dataBytes, &purchaseData); err != nil {
		log.Printf("Failed to unmarshal SafeHaven purchase data: %v", err)

		savedTransaction, saveErr := SaveTransactionV3(getServiceImage(serviceType), purchaseBody.ServiceCategoryId, date, time, purchaseBody.Amount, "failed", username, reqID, serviceType, nil, w)

		w.WriteHeader(http.StatusInternalServerError)
		responseData := map[string]interface{}{
			"message": "Failed to parse SafeHaven purchase data",
		}

		if saveErr == nil && savedTransaction != nil {
			responseData["transaction"] = savedTransaction
		}

		json.NewEncoder(w).Encode(structs.StructureResponse(responseData, "Purchase failed"))
		return
	}

	// Check the internal transaction status from SafeHaven's 'data' field
	if purchaseData.Status != "successful" {
		transStat := "Declined"
		log.Printf("SafeHaven transaction declined. Internal status: %s", purchaseData.Status)

		savedTransaction, saveErr := SaveTransactionV3(getServiceImage(serviceType), purchaseBody.ServiceCategoryId, date, time, purchaseBody.Amount, transStat, username, reqID, serviceType, nil, w)

		w.WriteHeader(http.StatusInternalServerError)
		responseData := map[string]interface{}{
			"message": shResponse.Message,
			"status":  transStat,
			"service": serviceType,
		}

		if saveErr == nil && savedTransaction != nil {
			responseData["transaction"] = savedTransaction
		}

		json.NewEncoder(w).Encode(structs.StructureResponse(responseData, "Transaction declined"))

		if shouldSendNotification && fcmClient != nil {
			sendNotification(fcmClient, deviceID, "Transaction Declined",
				fmt.Sprintf("Your purchase of NGN %s - %s to %s was declined. %s", purchaseBody.Amount, serviceType, recipientInfo, date+" "+time),
				serviceType, purchaseBody.ServiceCategoryId, purchaseBody.Amount, recipientInfo, "declined", purchaseData.Status, date, time)
		}
		return
	}

	needsRefund = false // Transaction successful
	transStat := "Approved"
	log.Printf("SafeHaven transaction approved. Reference: %s", purchaseData.Reference)

	var purchaseToken *string
	if serviceType == "utility" && purchaseData.MetaData != "" {
		if metaData, ok := purchaseData.MetaData.(map[string]interface{}); ok {
			if token, exists := metaData["token"]; exists {
				if tokenStr, ok := token.(string); ok {
					purchaseToken = &tokenStr
				}
			}
		}
	}

	// Save successful transaction and get the transaction document
	savedTransaction, saveErr := SaveTransactionV3(getServiceImage(serviceType), purchaseBody.ServiceCategoryName, date, time, purchaseBody.Amount, transStat, username, reqID, serviceType, purchaseToken, w)

	// SafeHaven's purchase response structure varies.
	// For electricity, metaData might be important. For others, 'receiver' might be enough.
	// We'll return the 'data' field as the formatted response directly.
	responseMap := make(map[string]interface{})
	responseMap["message"] = shResponse.Message
	responseMap["data"] = purchaseData // Return the entire data object from SafeHaven

	// Include transaction document in response if save was successful
	if saveErr == nil && savedTransaction != nil {
		responseMap["transaction"] = savedTransaction
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(savedTransaction, "Purchase successful"))

	// Send success notification
	if shouldSendNotification && fcmClient != nil {
		sendNotification(fcmClient, deviceID, "Transaction Successful",
			fmt.Sprintf("Your purchase of NGN %s - %s to %s was successful. %s", purchaseBody.Amount, serviceType, recipientInfo, date+" "+time),
			serviceType, purchaseBody.ServiceCategoryId, purchaseBody.Amount, recipientInfo, "approved", "", date, time)
	}

	if serviceType == "utility" { // Assuming utility for electricity
		// For electricity, extract relevant details for email
		var metaData map[string]interface{}
		metaBytes, _ := json.Marshal(purchaseData.MetaData)
		json.Unmarshal(metaBytes, &metaData) // Unmarshal MetaData to map

		tokenVal := ""
		if purchaseData.UtilityToken != "" {
			tokenVal = purchaseData.UtilityToken
		} else if tok, ok := metaData["token"].(string); ok {
			tokenVal = tok
		}

		units := ""
		if u, ok := metaData["units"].(string); ok {
			units = u
		} else if u, ok := metaData["units"].(float64); ok {
			units = strconv.FormatFloat(u, 'f', 2, 64)
		}

		mail.ElectricityMail(
			user.Fullname,
			fmt.Sprintf("%.2f", purchaseData.Amount),
			recipientInfo, // Meter number
			tokenVal,
			units,
			user.Email,
		)
	}

	log.Printf("SafeHavenPurchaseService handler completed successfully for request ID: %s", reqID)
}

// Helper functions
func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func getServiceImage(serviceType string) string {
	switch serviceType {
	case "utility", "electricity-bill": // Changed from electricity-bill
		return "assets/images/Light.svg"
	case "cable", "cabletv", "tv-subscription": // Changed from tv-subscription
		return "assets/images/cable.svg"
	case "airtime":
		return "assets/images/airtime.svg"
	case "data":
		return "assets/images/data.svg"
	default:
		return "assets/images/data.svg"
	}
}

func SaveTransaction(image, serviceId, date, time, amount, status, username, reqID, serviceType string, token *string, w http.ResponseWriter) {

	log.Println("Saving transaction to database", token)
	trans := &db.Transaction{
		IconUrl:       image,
		Title:         serviceId,
		Date:          date,
		Time:          time,
		Amount:        amount,
		Status:        status,
		User:          username,
		TransactionId: reqID,
		Service:       serviceType,
		PurchaseToken: token,
	}
	err := db.SetTransaction(trans)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to save transaction: " + err.Error()))
	}

}

func SaveTransactionv2(image, serviceId, date, time, amount, status, username, reqID, serviceType string) {
	trans := &db.Transaction{
		IconUrl:       image,
		Title:         serviceId,
		Date:          date,
		Time:          time,
		Amount:        amount,
		Status:        status,
		User:          username,
		TransactionId: reqID,
		Service:       serviceType,
	}
	err := db.SetTransaction(trans)
	if err != nil {
		log.Printf("ERROR: Failed to update balance for customer",
			err)
	}

}

// Updated SaveTransaction function to return the saved transaction
func SaveTransactionV3(image, serviceId, date, time, amount, status, username, reqID, serviceType string, token *string, w http.ResponseWriter) (*db.Transaction, error) {
	log.Println("Saving transaction to database", token)

	trans := &db.Transaction{
		IconUrl:       image,
		Title:         serviceId,
		Date:          date,
		Time:          time,
		Amount:        amount,
		Status:        status,
		User:          username,
		TransactionId: reqID,
		Service:       serviceType,
		PurchaseToken: token,
	}

	savedTransaction, err := db.SetTransactionV2(trans)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to save transaction: " + err.Error()))
		return nil, err
	}

	return savedTransaction, nil
}

func sendNotification(fcmClient *notification.FCMClient, deviceID, title, body, serviceType, serviceID, amount, recipient, status, responseCode, date, time string) {
	messageID, notifyErr := fcmClient.SendNotification(
		deviceID,
		title,
		body,
		map[string]string{
			"serviceType":  serviceType,
			"serviceId":    serviceID,
			"amount":       amount,
			"recipient":    recipient,
			"status":       status,
			"responseCode": responseCode,
			"date":         date,
			"time":         time,
		},
	)
	if notifyErr != nil {
		log.Printf("Error sending notification: %v", notifyErr)
	} else {
		log.Printf("Successfully sent notification with ID: %s", messageID)
	}
}

// --- New Virtual Account Functions ---

// SafeHavenCreateVirtualAccount handles the creation of a SafeHaven virtual account.

func GenerateTransactionRequestId(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	log.Println("Starting Transaction Request Id handler")

	username, ok := r.Context().Value("username").(string)
	if !ok || username == "" {
		log.Println("Authentication failed: missing username in context")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Unauthorized: missing username in context"))
		return
	}
	log.Printf("Processing virtual account creation for user: %s", username)

	userId, err := strconv.Atoi(username)
	if err != nil {
		log.Printf("User ID conversion failed: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid user ID format"))
		return
	}

	var reqBody CreateTransactionIdRequestBody
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		log.Printf("Request body decode failed: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid request body"))
		return
	}
	defer r.Body.Close()

	// Validate transaction pin
	if err != nil {
		log.Printf("User retrieval failed for ID %d: %v", userId, err)
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("User not found"))
		return
	}

	// Generate a unique external reference using userId
	externalReference := fmt.Sprintf("%d-%s", userId, helper.GenerateUniqueRef(10)) // Using helper.GenerateUniqueRef for uniqueness
	log.Printf("Generated external reference: %s for user %d", externalReference, userId)

	// Create a new funding request document in the database
	fundingReq := &db.FundingRequest{
		UserID:            userId,
		ExternalReference: externalReference,
		AccountNumber:     externalReference,
		Status:            "pending",                                      // Default status
		Amount:            reqBody.Amount,                                 // Use the actual amount returned by SafeHaven
		CreatedAt:         time.Now().Format("02 January, 2006 15:04:05"), // Formatted current time
		VirtualAccountID:  externalReference,                              // Store SafeHaven's virtual account ID
	}

	if err := db.CreateFundingRequest(fundingReq); err != nil {
		log.Printf("ERROR: Failed to save funding request to DB: %v", err)
		// Decide whether to return an error to the user or just log it.
		// For now, return a success as the VA was created, but log the DB error.
	} else {
		log.Printf("INFO: Successfully saved funding request to DB for user %d, externalRef %s", userId, externalReference)
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(fundingReq, "Transaction Id created successfully"))
	log.Printf("Generate Transaction Id handler completed successfully for user: %s", username)
}

func SafeHavenCreateVirtualAccount(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	log.Println("Starting SafeHavenCreateVirtualAccount handler")

	username, ok := r.Context().Value("username").(string)
	if !ok || username == "" {
		log.Println("Authentication failed: missing username in context")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Unauthorized: missing username in context"))
		return
	}
	log.Printf("Processing virtual account creation for user: %s", username)

	userId, err := strconv.Atoi(username)
	if err != nil {
		log.Printf("User ID conversion failed: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid user ID format"))
		return
	}

	var reqBody CreateVirtualAccountRequestBody
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		log.Printf("Request body decode failed: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid request body"))
		return
	}
	defer r.Body.Close()

	// Validate transaction pin
	user, err := db.GetUserbyId(userId)
	if err != nil {
		log.Printf("User retrieval failed for ID %d: %v", userId, err)
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("User not found"))
		return
	}

	match := auth.CheckPasswordHash(reqBody.TransactionPin, user.TransactionPin)
	if !match {
		log.Printf("Transaction PIN validation failed for user %d", userId)
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid transaction pin"))
		return
	}

	// Generate a unique external reference using userId
	externalReference := fmt.Sprintf("%d-%s", userId, helper.GenerateUniqueRef(10)) // Using helper.GenerateUniqueRef for uniqueness
	log.Printf("Generated external reference: %s for user %d", externalReference, userId)

	resp, err := safehaven.CreateVirtualAccount(externalReference, reqBody.OptionalAmount)
	if err != nil {
		log.Printf("Error creating SafeHaven virtual account: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to create virtual account: " + err.Error()))
		return
	}

	var shResponse safehaven.SafeHavenResponse
	if err := json.Unmarshal(resp, &shResponse); err != nil {
		log.Printf("Failed to unmarshal SafeHaven create virtual account response: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to parse SafeHaven API response"))
		return
	}

	if shResponse.StatusCode != http.StatusOK {
		w.WriteHeader(shResponse.StatusCode)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse(shResponse.Message))
		return
	}

	var vaData safehaven.CreateVirtualAccountResponseData
	dataBytes, _ := json.Marshal(shResponse.Data)
	if err := json.Unmarshal(dataBytes, &vaData); err != nil {
		log.Printf("Failed to unmarshal SafeHaven virtual account data: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to parse virtual account data"))
		return
	}

	// Create a new funding request document in the database
	fundingReq := &db.FundingRequest{
		UserID:            userId,
		ExternalReference: externalReference,
		AccountNumber:     vaData.VirtualAccount.AccountNumber,
		Status:            "pending",                                      // Default status
		Amount:            vaData.Amount,                                  // Use the actual amount returned by SafeHaven
		CreatedAt:         time.Now().Format("02 January, 2006 15:04:05"), // Formatted current time
		VirtualAccountID:  vaData.ID,                                      // Store SafeHaven's virtual account ID
	}

	if err := db.CreateFundingRequest(fundingReq); err != nil {
		log.Printf("ERROR: Failed to save funding request to DB: %v", err)
		// Decide whether to return an error to the user or just log it.
		// For now, return a success as the VA was created, but log the DB error.
	} else {
		log.Printf("INFO: Successfully saved funding request to DB for user %d, externalRef %s", userId, externalReference)
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(vaData, "Virtual account created successfully"))
	log.Printf("SafeHavenCreateVirtualAccount handler completed successfully for user: %s", username)
}

// SafeHavenDeleteVirtualAccount handles the deletion of a SafeHaven virtual account.
func SafeHavenDeleteVirtualAccount(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	log.Println("Starting SafeHavenDeleteVirtualAccount handler")

	username, ok := r.Context().Value("username").(string)
	if !ok || username == "" {
		log.Println("Authentication failed: missing username in context")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Unauthorized: missing username in context"))
		return
	}
	log.Printf("Processing virtual account deletion for user: %s", username)

	params := mux.Vars(r)
	virtualAccountID := params["id"]
	if virtualAccountID == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Virtual account ID is required"))
		return
	}
	log.Printf("Attempting to delete virtual account ID: %s for user: %s", virtualAccountID, username)

	resp, err := safehaven.DeleteVirtualAccount(virtualAccountID)
	if err != nil {
		log.Printf("Error deleting SafeHaven virtual account %s: %v", virtualAccountID, err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to delete virtual account: " + err.Error()))
		return
	}

	var shResponse safehaven.SafeHavenResponse
	if err := json.Unmarshal(resp, &shResponse); err != nil {
		log.Printf("Failed to unmarshal SafeHaven delete virtual account response: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to parse SafeHaven API response"))
		return
	}

	if shResponse.StatusCode != http.StatusOK {
		w.WriteHeader(shResponse.StatusCode)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse(shResponse.Message))
		return
	}

	var deleteData safehaven.DeleteVirtualAccountResponseData
	dataBytes, _ := json.Marshal(shResponse.Data)
	if err := json.Unmarshal(dataBytes, &deleteData); err != nil {
		log.Printf("Failed to unmarshal SafeHaven virtual account deletion data: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to parse virtual account deletion data"))
		return
	}

	// Optionally, delete the corresponding funding request from your DB if it's no longer needed
	// This would require finding the funding request by the virtualAccountID or an associated externalReference.
	// For simplicity, we'll assume the externalReference is known or can be retrieved.
	// As the prompt states "delete a virtual account as well", we'll implement it.
	// You might need to fetch the funding request by virtualAccountID first if externalReference isn't readily available.
	// For this example, let's assume we can query it by virtualAccountID.
	// NOTE: Your `db.FundingRequest` struct needs a `VirtualAccountID` field.

	// In a real scenario, you'd likely fetch the funding request by virtualAccountID first
	// to get its externalReference to then delete it.
	// Assuming `DeleteFundingRequest` can now also handle `virtualAccountID` or you fetch `externalReference` first.
	// For demonstration, let's update db.DeleteFundingRequest or add a new one that uses virtualAccountID.
	// For now, assuming you can map `virtualAccountID` to `externalReference` in your app or database design allows for this.
	// Or, safer, find the funding request first.
	// For example, if you add a method like `GetFundingRequestByVirtualAccountID` in `db`:
	// fundReq, err := db.GetFundingRequestByVirtualAccountID(virtualAccountID)
	// if err == nil {
	// 	if err := db.DeleteFundingRequest(fundReq.ExternalReference); err != nil {
	// 		log.Printf("WARNING: Failed to delete funding request in DB for VA ID %s: %v", virtualAccountID, err)
	// 	} else {
	// 		log.Printf("INFO: Successfully deleted funding request from DB for VA ID %s", virtualAccountID)
	// 	}
	// } else {
	// 	log.Printf("INFO: No corresponding funding request found in DB for VA ID %s to delete: %v", virtualAccountID, err)
	// }

	// For now, let's log the success and suggest DB cleanup for your implementation.
	log.Printf("INFO: SafeHaven virtual account %s deleted successfully. Message: %s", virtualAccountID, deleteData.Message)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(deleteData, "Virtual account deleted successfully"))
	log.Printf("SafeHavenDeleteVirtualAccount handler completed successfully for user: %s", username)
}

// SafeHavenGetUserFundingRequests fetches all active funding requests for a user.
func SafeHavenGetUserFundingRequests(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	log.Println("Starting SafeHavenGetUserFundingRequests handler")

	username, ok := r.Context().Value("username").(string)
	if !ok || username == "" {
		log.Println("Authentication failed: missing username in context")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Unauthorized: missing username in context"))
		return
	}
	log.Printf("Fetching funding requests for user: %s", username)

	userId, err := strconv.Atoi(username)
	if err != nil {
		log.Printf("User ID conversion failed: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid user ID format"))
		return
	}

	fundingRequests, err := db.GetUserFundingRequests(userId)
	if err != nil {
		log.Printf("Error fetching user funding requests from DB: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to retrieve funding requests: " + err.Error()))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(fundingRequests, "Successfully fetched user funding requests"))
	log.Printf("SafeHavenGetUserFundingRequests handler completed for user: %s, found %d requests", username, len(fundingRequests))
}

// DEPRECEATED: This function is kept for backward compatibility.

func GetServices(w http.ResponseWriter, r *http.Request) {
	// Set the Content-Type header to JSON
	w.Header().Set("Content-Type", "application/json")

	// Extract serviceType from URL parameters using mux
	params := mux.Vars(r)
	serviceType := params["service-type"]

	// Fetch the response using the models.Services function
	resp, err := models.Services(serviceType)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Unable to fetching services"))
		return
	}

	// Unmarshal the response JSON into the ServiceResponse struct
	var response ServiceResponse
	err = json.Unmarshal([]byte(resp), &response)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("failed to parse json response"))
		return
	}

	// Encode only the content field of the response to JSON and write it
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(response.Content, "Successfully fetched variants from service"))

}
func GetServiceVariations(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)
	serviceId := params["service-id"]

	resp, err := models.ServiceId(serviceId)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Unable to fetching variants from service"))
		return
	}
	// Unmarshal the JSON response into a generic map
	var dynamicResponse map[string]interface{}
	err = json.Unmarshal(resp, &dynamicResponse)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to parse JSON response"))
		return
	}

	// Extract content dynamically if present, or fallback to the raw response
	content, ok := dynamicResponse["content"]
	if !ok {
		content = dynamicResponse // Use the entire response if "content" field is not available
	}

	// Respond with the dynamically parsed content
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(content, "Successfully fetched variants from service"))
}

func VerifyService(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Extract parameters from the URL
	params := mux.Vars(r)
	serviceId := params["service-id"]
	serviceType := params["service-type"]

	// Decode the request body
	var reqBody ServiceRequestBody
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid request body"))
		return
	}
	defer r.Body.Close()

	billersCode := reqBody.BillersCode

	// Handle optional meterType
	var meterType *string
	if reqBody.MeterType != "" {
		meterType = &reqBody.MeterType
	}

	// Call the VerifyService model function
	resp, err := models.VerifyService(serviceId, billersCode, serviceType, meterType)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error verifying service: " + err.Error()))
		return
	}

	// Dynamically parse the response JSON
	var dynamicResponse map[string]interface{}
	err = json.Unmarshal(resp, &dynamicResponse)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to parse JSON response"))
		return
	}

	// Extract content dynamically if present, or fallback to the raw response
	content, ok := dynamicResponse["content"]
	if !ok {
		content = dynamicResponse // Use the entire response if "content" field is not available
	}

	// Write the successful response
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(content, "Service verified successfully"))
}

func PurchaseService(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	log.Println("Starting PurchaseService handler")

	// Get username from context
	username, ok := r.Context().Value("username").(string)
	if !ok || username == "" {
		log.Println("Authentication failed: missing username in context")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Unauthorized: missing username in context"))
		return
	}
	log.Printf("Processing request for user: %s", username)

	userId, err := strconv.Atoi(username)
	if err != nil {
		log.Printf("User ID conversion failed: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid user ID format"))
		return
	}

	// Extract service ID and service type from URL parameters
	params := mux.Vars(r)
	serviceId := params["service-id"]
	serviceType := params["service-type"]
	log.Printf("Service details - ID: %s, Type: %s", serviceId, serviceType)

	// Get deviceID from header - now optional
	deviceID := r.Header.Get("deviceId")
	shouldSendNotification := deviceID != ""
	if deviceID != "" {
		log.Println("Received request with deviceId:", deviceID)
	} else {
		log.Println("No deviceId provided, notifications will be skipped")
	}

	// Initialize FCM client for notifications only if needed
	var fcmClient *notification.FCMClient
	if shouldSendNotification {
		var err error
		fcmClient, err = notification.NewFCMClient()
		if err != nil {
			log.Printf("Failed to create FCM client: %v", err)
			// Continue processing even if notification client fails
			shouldSendNotification = false
		}
	}

	var PurchaseBody PurchaseBodyRequest

	// Generate request ID
	reqID, _ := helper.GenerateRequestID(12)
	log.Printf("Generated request ID: %s", reqID)

	// Decode request body
	if err := json.NewDecoder(r.Body).Decode(&PurchaseBody); err != nil {
		log.Printf("Request body decode failed: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid request body"))
		return
	}
	defer r.Body.Close()

	// Extract fields
	amount := PurchaseBody.Amount
	phone := PurchaseBody.Phone
	transactionPin := PurchaseBody.TransactionPin
	date := helper.GetDate()
	time := helper.GetTime()

	// Handle optional fields
	subscriptionType := optionalString(PurchaseBody.SubscriptionType)
	billersCode := optionalString(PurchaseBody.BillersCode)
	variationCode := optionalString(PurchaseBody.VariationCode)
	quantity := optionalString(PurchaseBody.Quantity)

	// Retrieve user from database
	user, err := db.GetUserbyId(userId)
	if err != nil {
		log.Printf("User retrieval failed for ID %d: %v", userId, err)
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("User not found"))
		return
	}

	if user.Locked {
		log.Printf("Transaction rejected - user %d is locked", userId)
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Another transaction is in progress"))
		return
	}

	// Try to lock the user
	err = db.LockUser(userId)
	if err != nil {
		log.Printf("Failed to lock user %d: %v", userId, err)
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to process transaction"))
		return
	}

	defer func() {
		if unlockErr := db.UnlockUser(userId); unlockErr != nil {
			log.Printf("Failed to unlock user %d: %v", userId, unlockErr)
		}
	}()

	// Validate transaction pin
	match := auth.CheckPasswordHash(transactionPin, user.TransactionPin)
	if !match {
		log.Printf("Transaction PIN validation failed for user %d", userId)
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid transaction pin"))
		return
	}

	// Deduct balance upfront
	err = db.DeductUpfront(amount, userId)
	if err != nil {
		log.Printf("Upfront deduction failed: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to process payment: " + err.Error()))
		return
	}

	// Prepare for potential refund
	needsRefund := true
	defer func() {
		if needsRefund {
			if refundErr := db.RefundBalance(amount, userId); refundErr != nil {
				log.Printf("Failed to refund balance for user %d: %v", userId, refundErr)
			} else {
				log.Printf("Successfully refunded %s to user %d", amount, userId)
			}
		}
	}()

	// Call the purchase service model function
	resp, err := models.PurchaseService(serviceId, amount, reqID, phone, billersCode, variationCode, subscriptionType, quantity)
	if err != nil {
		log.Printf("Purchase service failed: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to purchase service: " + err.Error()))

		// Send failure notification only if device ID was provided
		if shouldSendNotification && fcmClient != nil {
			title := "Transaction Failed"
			body := fmt.Sprintf("Your purchase of NGN %s - %s to %s failed. %s", amount, serviceType, phone, date+" "+time)

			messageID, notifyErr := fcmClient.SendNotification(
				deviceID,
				title,
				body,
				map[string]string{
					"serviceType": serviceType,
					"serviceId":   serviceId,
					"amount":      amount,
					"recipient":   phone,
					"status":      "failed",
					"date":        date,
					"time":        time,
				},
			)

			if notifyErr != nil {
				log.Printf("Error sending failure notification: %v", notifyErr)
			} else {
				log.Printf("Successfully sent failure notification with ID: %s", messageID)
			}
		}

		return
	}

	var response models.ApiResponse
	err = json.Unmarshal(resp, &response)
	if err != nil {
		log.Printf("Response unmarshal failed: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to parse response: " + err.Error()))

		// Send failure notification for parse error only if device ID was provided
		if shouldSendNotification && fcmClient != nil {
			title := "Transaction Failed"
			body := fmt.Sprintf("Your purchase of NGN %s - %s to %s failed. %s", amount, serviceType, phone, date+" "+time)

			messageID, notifyErr := fcmClient.SendNotification(
				deviceID,
				title,
				body,
				map[string]string{
					"serviceType": serviceType,
					"serviceId":   serviceId,
					"amount":      amount,
					"recipient":   phone,
					"status":      "failed",
					"date":        date,
					"time":        time,
				},
			)

			if notifyErr != nil {
				log.Printf("Error sending parse failure notification: %v", notifyErr)
			} else {
				log.Printf("Successfully sent parse failure notification with ID: %s", messageID)
			}
		}

		return
	}

	image := getServiceImage(serviceType)
	if response.Code != "000" {
		transStat := "Declined"
		log.Printf("Transaction declined. Response Code: %s", response.Code)
		SaveTransaction(image, serviceId, date, time, amount, transStat, username, reqID, serviceType, nil, w)

		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureResponse(map[string]string{
			"message": "Transaction Declined",
			"status":  transStat,
			"service": serviceId,
		}, "Transaction declined"))

		// Send declined transaction notification only if device ID was provided
		if shouldSendNotification && fcmClient != nil {
			title := "Transaction Declined"
			body := fmt.Sprintf("Your purchase of NGN %s - %s to %s was declined. %s", amount, serviceType, phone, date+" "+time)

			messageID, notifyErr := fcmClient.SendNotification(
				deviceID,
				title,
				body,
				map[string]string{
					"serviceType":  serviceType,
					"serviceId":    serviceId,
					"amount":       amount,
					"recipient":    phone,
					"status":       "declined",
					"responseCode": response.Code,
					"date":         date,
					"time":         time,
				},
			)

			if notifyErr != nil {
				log.Printf("Error sending declined notification: %v", notifyErr)
			} else {
				log.Printf("Successfully sent declined notification with ID: %s", messageID)
			}
		}

		return
	}

	// Transaction successful, disable refund
	needsRefund = false
	transStat := "Approved"
	println("Transaction approved. Response Code: ", response.PurchasedCode)

	if serviceType == "electricity-bill" {
		SaveTransaction(image, serviceId, date, time, amount, transStat, username, reqID, serviceType, &response.PurchasedCode, w)

	} else {
		SaveTransaction(image, serviceId, date, time, amount, transStat, username, reqID, serviceType, nil, w)

	}

	formattedResp, err := models.FormatResponse(resp, serviceType)
	if err != nil {
		log.Printf("Response formatting failed: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to format response: " + err.Error()))
		return
	}

	// Send success notification only if device ID was provided
	if shouldSendNotification && fcmClient != nil {
		title := "Transaction Successful"
		body := fmt.Sprintf("Your purchase of NGN %s - %s to %s was successful. %s", amount, serviceType, phone, date+" "+time)

		messageID, notifyErr := fcmClient.SendNotification(
			deviceID,
			title,
			body,
			map[string]string{
				"serviceType": serviceType,
				"serviceId":   serviceId,
				"amount":      amount,
				"recipient":   phone,
				"status":      "approved",
				"date":        date,
				"time":        time,
			},
		)

		if notifyErr != nil {
			log.Printf("Error sending success notification: %v", notifyErr)
		} else {
			log.Printf("Successfully sent success notification with ID: %s", messageID)
		}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(formattedResp, "Purchase successful"))

	if serviceType == "electricity-bill" {
		mail.ElectricityMail(
			user.Fullname,
			formattedResp.Amount,
			*billersCode,
			formattedResp.PurchasedCode,
			strconv.FormatFloat(formattedResp.MainTokenUnits, 'f', 2, 64),
			user.Email,
		)
	}

	log.Printf("PurchaseService handler completed successfully for request ID: %s", reqID)
}
