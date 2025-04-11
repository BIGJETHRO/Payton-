package controller

import (
	"app/auth"
	"app/db"
	"app/helper"
	"app/mail"
	"app/models"
	"app/notification"
	structs "app/struct"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"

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

// Helper functions
func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func getServiceImage(serviceType string) string {
	switch serviceType {
	case "electricity-bill":
		return "assets/images/Light.svg"
	case "tv-subscription":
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
