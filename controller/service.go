package controller

import (
	"app/auth"
	"app/db"
	"app/helper"
	"app/models"
	"encoding/json"
	"strconv"
	"fmt"
	"io"
	"net/http"

	"github.com/gorilla/mux"
)

var PurchaseBody struct {
	BillersCode      string `json:"recipient,omit_empty"`     //Optional
	SubscriptionType string `json:"payment_type,omitempty"`   // Optional field
	VariationCode    string `json:"variation_code,omitempty"` // Optional
	Amount           string `json:"amount"`
	Phone            string `json:"phone"`
	RequestID        string `json:"request_id"`
	Quantity         string `json:"quantity,omitempty"` // Optional field
	TransactionPin   string `json:"transaction_pin"`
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

// Define the ServiceResponse struct
type ServiceResponse struct {
	Content []Service `json:"content"`
}

func GetServices(w http.ResponseWriter, r *http.Request) {
	// Extract serviceType from URL parameters using mux
	params := mux.Vars(r)
	serviceType := params["service-type"]

	// Fetch the response using the models.Services function
	resp, err := models.Services(serviceType)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Unmarshal the response JSON into the ServiceResponse struct
	var response ServiceResponse
	err = json.Unmarshal([]byte(resp), &response)
	if err != nil {
		http.Error(w, "Failed to parse JSON response", http.StatusInternalServerError)
		return
	}

	// Set the Content-Type header to JSON
	w.Header().Set("Content-Type", "application/json")

	// Encode only the content field of the response to JSON and write it
	if err := json.NewEncoder(w).Encode(response.Content); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func GetServiceVariations(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	serviceId := params["service-id"]

	resp, err := models.ServiceId(serviceId)

	if err != nil {
		io.WriteString(w, err.Error())
		w.WriteHeader(500)
		return
	}

	io.WriteString(w, string(resp))

}

func VerifyService(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)

	serviceId := params["service-id"]
	serviceType := params["service-type"]

	// Extract billersCode and meterType from the request body
	var reqBody struct {
		BillersCode string `json:"recipient"`
		MeterType   string `json:"meter_type,omitempty"` // Optional field
	}

	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {

		http.Error(w, "Invalid request body", http.StatusBadRequest)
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
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Write the response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(resp); err != nil {
		http.Error(w, "Failed to write response", http.StatusInternalServerError)
	}
}

func PurchaseService(w http.ResponseWriter, r *http.Request) {
	username, ok := r.Context().Value("username").(string)
	if !ok || username == "" {
		http.Error(w, "Unauthorized: missing username in context", http.StatusUnauthorized)
		return
	}

	userId, err := strconv.Atoi(username)
	if err != nil {
		http.Error(w, "Invalid user ID format", http.StatusBadRequest)
		return
	}

	// Extract service id and service type from URL parameters
	params := mux.Vars(r)
	serviceId := params["service-id"]
	serviceType := params["service-type"]

	// Generate the full request ID
	reqID, _ := helper.GenerateRequestID(12)

	if err := json.NewDecoder(r.Body).Decode(&PurchaseBody); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Extract values from the decoded body
	amount := PurchaseBody.Amount
	phone := PurchaseBody.Phone
	transactionPin := PurchaseBody.TransactionPin
	date := helper.GetDate()
	time := helper.GetTime()

	// Handle optional fields
	var subscriptionType *string
	if PurchaseBody.SubscriptionType != "" {
		subscriptionType = &PurchaseBody.SubscriptionType
	}

	var billersCode *string
	if PurchaseBody.BillersCode != "" {
		billersCode = &PurchaseBody.BillersCode
	}

	var variationCode *string
	if PurchaseBody.VariationCode != "" {
		variationCode = &PurchaseBody.VariationCode
	}

	var quantity *string
	if PurchaseBody.Quantity != "" {
		quantity = &PurchaseBody.Quantity
	}

	// Retrieve user from DB
	user, err := db.GetUserbyId(userId)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Validate the transaction pin
	match := auth.CheckPasswordHash(transactionPin, user.TransactionPin)
	if !match {
		http.Error(w, "Invalid transaction pin", http.StatusUnauthorized)
		return
	}

	// Check if user has sufficient balance
	_, err = db.CheckBalance(amount, userId)
	if err != nil {
		http.Error(w, "Insufficient balance "+err.Error(), http.StatusBadRequest)
		return
	}

	// Call the Purchase Service model function
	resp, err := models.PurchaseService(serviceId, amount, reqID, phone, billersCode, variationCode, subscriptionType, quantity)
	if err != nil {
		
		  
		io.WriteString(w, err.Error())
		http.Error(w, "Failed to purchase service", http.StatusInternalServerError)
		return
	}


	   // Log both the error and response
	fmt.Printf("PurchaseService Response: %s\n", string(resp))
	var response models.ApiResponse
	err = json.Unmarshal(resp, &response)
	if err != nil {
		io.WriteString(w, err.Error())
		http.Error(w, "Failed to parse response", http.StatusInternalServerError)
		return
	}

	// Handle image assignment based on service type
	var image string
	switch serviceType {
	case "electricity-bill":
		image = "assets/images/Light.svg"
	case "tv-subscription":
		image = "assets/images/cable.svg"
	case "airtime":
		image = "assets/images/airtime.svg"
	case "data":
		image = "assets/images/data.svg"
	default:
		image = "assets/images/data.svg"
	}

	// Handle transaction status based on response code
	var transStat string
	if response.Code != "000" {
		transStat = "Declined"
		trans := &db.Transaction{
			IconUrl:      image,
			Title:        serviceId,
			Date:         date,
			Time:         time,
			Amount:       amount,
			Status:       transStat,
			TransctionId: reqID,
			Service:      serviceType,
			User:         username,
		}
		err := db.SetTransaction(trans)
		if err != nil {
			io.WriteString(w, err.Error())
			http.Error(w, "Failed to save transaction", http.StatusBadRequest)
			return
		}

		w.WriteHeader(http.StatusInternalServerError)
		response := map[string]string{
			"message": "Transaction Declined",
			"status":  transStat,
			"service": serviceId,
		}
		respBytes, _ := json.Marshal(response)
		w.Write(respBytes)
		return
	} else {
		transStat = "Approved"
		db.WalletTrans(amount, userId)

		trans := &db.Transaction{
			IconUrl:      image,
			Title:        serviceId,
			Date:         date,
			Time:         time,
			Amount:       amount,
			Status:       transStat,
			User:         username,
			TransctionId: reqID,
			Service:      serviceType,
		}
		err := db.SetTransaction(trans)
		if err != nil {
			io.WriteString(w, err.Error())
			http.Error(w, "Failed to save transaction", http.StatusInternalServerError)
			return
		}
	}

	// Format the response and send it to the client
	formattedResp, err := models.FormatResponse(resp, serviceType)
	if err != nil {
		io.WriteString(w, err.Error())
		http.Error(w, "Failed to format response", http.StatusInternalServerError)
		return
	}

	simp, _ := json.Marshal(formattedResp)
	io.WriteString(w, string(simp))
}
