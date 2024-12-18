package controller

import (
	"app/auth"
	"app/db"
	"app/helper"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type TransferBody struct {
	Amount         string `json:"amount"`
	TransactionPin string `json:"transaction_pin"`
	To             string `json:"to"`
}

func TransferToUser(w http.ResponseWriter, r *http.Request) {
	// Get the username from the context (assuming it's set in the middleware)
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

	// Decode the request body into TransferBody struct
	var transferBody TransferBody
	if err := json.NewDecoder(r.Body).Decode(&transferBody); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Extract data from the request body
	amount := transferBody.Amount
	transactionPin := transferBody.TransactionPin
	receiver := transferBody.To

	recieverId, err := strconv.Atoi(receiver)
	if err != nil {
		http.Error(w, "Invalid receiver ID format", http.StatusBadRequest)
		return
	}

	// Retrieve the sender user from the database
	user, err := db.GetUserbyId(userId)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Validate the transaction pin for the sender
	match := auth.CheckPasswordHash(transactionPin, user.TransactionPin)
	print(match)
	if !match {
		http.Error(w, "Invalid transaction pin", http.StatusUnauthorized)
		return
	}

	// Perform the fund transfer
	err = db.TransferFunds(amount, userId, recieverId)

	date := helper.GetDate()
	time := helper.GetTime()
	// Generate the full request ID
	reqID, _ := helper.GenerateRequestID(12)

	if err != nil {
		// If there is an error during the transfer, return an appropriate message
		http.Error(w, fmt.Sprintf("Transfer failed: %v", err), http.StatusBadRequest)
		return
	}

	image := "assets/images/transfer.svg"

	trans := &db.Transaction{
		IconUrl:      image,
		Title:        "Internal",
		Date:         date,
		Time:         time,
		Amount:       amount,
		Status:       "Approved",
		TransctionId: reqID,
		Service:      "Transfer",
		User:         username,
		Recipient:    receiver,
	}
	err = db.SetTransaction(trans)
	if err != nil {
		io.WriteString(w, err.Error())
		http.Error(w, "Failed to save transaction", http.StatusBadRequest)
		return
	}

	amountInt, err := strconv.Atoi(amount)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Invalid amount format",
		})
		return
	}

	// Return a success response
	response := map[string]interface{}{
		"amount":           amountInt,
		"status":           "success",
		"phone":            user.Phone,
		"email":            user.Email,
		"product_name":     "Transfer",
		"transaction_id":   reqID,
		"transaction_date": date + " " + time,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func FetchUserByTag(w http.ResponseWriter, r *http.Request) {
	// Get the email and fullname from the request (assumed to be in the request body)
	params := mux.Vars(r)
	userTag := params["tag"]
	// Fetch the user from the database using the generated tag
	user, err := db.GetUserDetailsByTag(userTag)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Respond with the user details
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(user)
}
