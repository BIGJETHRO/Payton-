package controller

import (
	"app/controller/auth"
	"app/db"
	"app/helper"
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

func TransferToUserV2(w http.ResponseWriter, r *http.Request) {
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
		IconUrl:       image,
		Title:         "Internal",
		Date:          date,
		Time:          time,
		Amount:        amount,
		Status:        "Approved",
		TransactionId: reqID,
		Service:       "Transfer",
		User:          username,
		Recipient:     receiver,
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

	fcmClient, err := notification.NewFCMClient()
	if err != nil {
		log.Printf("Failed to create FCM client: %v", err)
		// Continue processing even if notification client fails
	}

	if fcmClient != nil && user.DeviceId != nil {
		title := "Transfer Successful"
		body := fmt.Sprintf("Withdrawal of NGN %s failed", amount)

		messageID, notifyErr := fcmClient.SendNotification(
			*user.DeviceId,
			title,
			body,
			map[string]string{
				"serviceType": "Transfer",
				"amount":      amount,
				"recipient":   user.Fullname,
				"status":      "failed",
			},
		)

		if notifyErr != nil {
			log.Printf("Error sending failure notification: %v", notifyErr)
		} else {
			log.Printf("Successfully sent failure notification with ID: %s", messageID)
		}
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

	receiverId, err := strconv.Atoi(receiver)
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

	if userId == receiverId {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("You cannot transfer funds to yourself"))
		return
	}

	// Fetch receiver information before the transfer
	receiverUser, err := db.GetUserbyId(receiverId)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Recipient user not found"))
		return
	}

	// Initialize FCM client for notifications
	fcmClient, err := notification.NewFCMClient()
	if err != nil {
		log.Printf("Failed to create FCM client: %v", err)
		// Continue processing even if notification client fails
	}

	// Perform the fund transfer
	err = db.TransferFunds(amount, userId, receiverId)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse(fmt.Sprintf("Transfer failed: %v", err)))

		// Send failure notification only to the sender
		if fcmClient != nil && user.DeviceId != nil {
			title := "Transfer Failed"
			body := fmt.Sprintf("Transfer of NGN %s to %s failed: %v", amount, receiverUser.Fullname, err)

			messageID, notifyErr := fcmClient.SendNotification(
				*user.DeviceId,
				title,
				body,
				map[string]string{
					"serviceType": "Transfer",
					"amount":      amount,
					"recipient":   receiverUser.Fullname,
					"status":      "failed",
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

	// If we're here, the transfer was successful

	// Prepare transaction details
	date := helper.GetDate()
	time := helper.GetTime()
	reqID, _ := helper.GenerateRequestID(12)
	image := "assets/images/transfer.svg"

	trans := &db.Transaction{
		IconUrl:       image,
		Title:         "Internal",
		Date:          date,
		Time:          time,
		Amount:        amount,
		Status:        "Approved",
		TransactionId: reqID,
		Service:       "Transfer",
		User:          username,
		Recipient:     receiver,
	}
	err = db.SetTransaction(trans)
	if err != nil {
		log.Printf("Failed to save transaction: %v", err)
		// Continue processing even if transaction record fails
	}

	amountInt, err := strconv.Atoi(amount)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid amount format"))
		return
	}

	// Send success notification to the sender
	if fcmClient != nil && user.DeviceId != nil {
		title := "Transfer Successful"
		body := fmt.Sprintf("You successfully transferred NGN %s to %s", amount, receiverUser.Fullname)

		messageID, notifyErr := fcmClient.SendNotification(
			*user.DeviceId,
			title,
			body,
			map[string]string{
				"serviceType": "Transfer",
				"amount":      amount,
				"recipient":   receiverUser.Fullname,
				"status":      "success",
			},
		)

		if notifyErr != nil {
			log.Printf("Error sending success notification to sender: %v", notifyErr)
		} else {
			log.Printf("Successfully sent success notification to sender with ID: %s", messageID)
		}
	}

	// Send notification to the receiver
	if fcmClient != nil && receiverUser.DeviceId != nil {
		title := "Funds Received"
		body := fmt.Sprintf("You received NGN %s from %s", amount, user.Fullname)

		messageID, notifyErr := fcmClient.SendNotification(
			*receiverUser.DeviceId,
			title,
			body,
			map[string]string{
				"serviceType": "Transfer",
				"amount":      amount,
				"sender":      user.Fullname,
				"status":      "received",
			},
		)

		if notifyErr != nil {
			log.Printf("Error sending notification to receiver: %v", notifyErr)
		} else {
			log.Printf("Successfully sent notification to receiver with ID: %s", messageID)
		}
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
