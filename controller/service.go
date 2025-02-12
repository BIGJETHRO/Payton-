package controller

import (
	"app/auth"
	"app/db"
	"app/helper"
	"app/mail"
	"app/models"
	structs "app/struct"
	"encoding/json"
	"errors"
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
	RequestID        string `json:"request_id" validate:"required"`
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

	// Get username from context
	username, ok := r.Context().Value("username").(string)
	if !ok || username == "" {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Unauthorized: missing username in context"))
		return
	}

	userId, err := strconv.Atoi(username)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid user ID format"))
		return
	}

	// Extract service ID and service type from URL parameters
	params := mux.Vars(r)
	serviceId := params["service-id"]
	serviceType := params["service-type"]

	var PurchaseBody PurchaseBodyRequest

	// Generate request ID
	reqID, _ := helper.GenerateRequestID(12)

	// Decode request body
	if err := json.NewDecoder(r.Body).Decode(&PurchaseBody); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid request body"))
		return
	}
	defer r.Body.Close()

	// Extract fields from the decoded body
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
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("User not found"))
		return
	}

	// Validate transaction pin
	match := auth.CheckPasswordHash(transactionPin, user.TransactionPin)
	if !match {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid transaction pin"))
		return
	}

	// Check user balance
	_, err = db.CheckBalance(amount, userId)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Insufficient balance: " + err.Error()))
		return
	}

	// Call the purchase service model function
	resp, err := models.PurchaseService(serviceId, amount, reqID, phone, billersCode, variationCode, subscriptionType, quantity)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to purchase service: " + err.Error()))
		return
	}

	log.Printf("Raw API Response: %s", string(resp))

	var response models.ApiResponse
	err = json.Unmarshal(resp, &response)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to parse response: " + err.Error()))
		return
	}

	// Assign appropriate image based on service type
	image := getServiceImage(serviceType)

	// Handle transaction status
	var transStat string
	if response.Code != "000" {
		transStat = "Declined"
		SaveTransaction(image, serviceId, date, time, amount, transStat, username, reqID, serviceType, w)

		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureResponse(map[string]string{
			"message": "Transaction Declined",
			"status":  transStat,
			"service": serviceId,
		}, "Transaction declined"))
		return
	}

	transStat = "Approved"
	db.WalletTrans(amount, userId)
	SaveTransaction(image, serviceId, date, time, amount, transStat, username, reqID, serviceType, w)

	// Format response and send to client
	formattedResp, err := models.FormatResponse(resp, serviceType)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to format response: " + err.Error()))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(formattedResp, "Purchase successful"))

	if serviceType == "electricity-bill" {
		mail.ElectricityMail(
			user.Fullname,
			formattedResp.Amount,
			*billersCode, // Meter Number
			formattedResp.MainToken,
			strconv.FormatFloat(formattedResp.MainTokenUnits, 'f', 2, 64),
			user.Email,
		)
	}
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

func SaveTransaction(image, serviceId, date, time, amount, status, username, reqID, serviceType string, w http.ResponseWriter) {
	trans := &db.Transaction{
		IconUrl:      image,
		Title:        serviceId,
		Date:         date,
		Time:         time,
		Amount:       amount,
		Status:       status,
		User:         username,
		TransctionId: reqID,
		Service:      serviceType,
	}
	err := db.SetTransaction(trans)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to save transaction: " + err.Error()))
	}

}

func SaveTransactionv2(image, serviceId, date, time, amount, status, username, reqID, serviceType string) {
	trans := &db.Transaction{
		IconUrl:      image,
		Title:        serviceId,
		Date:         date,
		Time:         time,
		Amount:       amount,
		Status:       status,
		User:         username,
		TransctionId: reqID,
		Service:      serviceType,
	}
	err := db.SetTransaction(trans)
	if err != nil {
		log.Printf("ERROR: Failed to update balance for customer",
			err)
	}

}
