package controller

import (
	"app/auth"
	"app/db"
	"app/helper"
	structs "app/struct"
	"encoding/json"
	"errors"
	"fmt"
	"log"

	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type TransferBody struct {
	Amount         string `json:"amount" validate:"required,numeric,gt=0"`
	TransactionPin string `json:"transaction_pin" validate:"required,len=4"`
	To             string `json:"to" validate:"required"`
}

func (t *TransferBody) Validate() error {
	amount, err := strconv.ParseFloat(t.Amount, 64)
	if err != nil {
		return errors.New("amount must be a valid number")
	}
	if amount <= 0 {
		return errors.New("amount must be greater than 0")
	}
	return nil
}

func TransferToUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Get the username from the context
	username, ok := r.Context().Value("username").(string)
	if !ok || username == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Unauthorized: missing username in context"))
		return
	}

	userId, err := strconv.Atoi(username)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid user ID format"))
		return
	}

	// Decode the request body into TransferBody struct
	var transferBody TransferBody
	if err := json.NewDecoder(r.Body).Decode(&transferBody); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid request body"))
		return
	}
	defer r.Body.Close()

	if err := transferBody.Validate(); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse(err.Error()))
		return
	}

	amount := transferBody.Amount
	transactionPin := transferBody.TransactionPin
	receiver := transferBody.To

	recieverId, err := strconv.Atoi(receiver)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid receiver ID format"))
		return
	}

	// Retrieve the sender user from the database
	user, err := db.GetUserbyId(userId)
	if err != nil {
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
	// Validate the transaction pin for the sender
	match := auth.CheckPasswordHash(transactionPin, user.TransactionPin)
	if !match {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid transaction pin"))
		return
	}

	if userId == recieverId {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("You cannot transfer funds to yourself"))
		return
	}

	// Perform the fund transfer
	err = db.TransferFunds(amount, userId, recieverId)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse(fmt.Sprintf("Transfer failed: %v", err)))
		return
	}

	// Prepare transaction details
	date := helper.GetDate()
	time := helper.GetTime()
	reqID, _ := helper.GenerateRequestID(12)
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
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to save transaction"))
		return
	}

	amountInt, err := strconv.Atoi(amount)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid amount format"))
		return
	}

	// Return success response
	response := map[string]interface{}{
		"amount":           amountInt,
		"status":           "success",
		"phone":            user.Phone,
		"email":            user.Email,
		"product_name":     "Transfer",
		"transaction_id":   reqID,
		"transaction_date": date + " " + time,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(response, "Transfer completed successfully"))
}

func FetchUserByTag(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Extract the user tag from the request parameters
	params := mux.Vars(r)
	userTag := params["tag"]

	// Fetch the user from the database using the tag
	user, err := db.GetUserDetailsByTag(userTag)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("User not found"))
		return
	}

	// Format and send the response with the user details
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(user, "User fetched successfully"))
}
