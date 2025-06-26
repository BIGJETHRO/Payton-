package auth

import (
	"app/db"
	structs "app/struct"
	"encoding/json"
	"net/http"
	"strconv"
)

type TransactionPinBody struct {
	TransactionPin string `json:"transaction_pin,omitempty" validate:"required,len=4,numeric"` // Must be exactly 4 digits
}

type UpdateTransactionPinBody struct {
	OldTransactionPin string `json:"old_pin" validate:"required,len=4,numeric"`
	NewTransactionPin string `json:"new_pin" validate:"required,len=4,numeric"`
}

func CreateTransactionPin(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	username, ok := r.Context().Value("username").(string)
	if !ok || username == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Unathorized missing username"))
		return
	}

	var TransactionPinBody TransactionPinBody

	if err := json.NewDecoder(r.Body).Decode(&TransactionPinBody); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid request format" + err.Error()))
		return

	}
	defer r.Body.Close()

	print(username)

	userId, err := strconv.Atoi(username)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid user Id" + err.Error()))
		return
	}

	transactionPin := TransactionPinBody.TransactionPin
	print(userId)

	user, err := db.GetUserbyId(userId)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("User not found"))
		return
	}

	if user.PinSet {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Pin has already been set"))
		return
	}

	transactionPin, err = HashPassword(transactionPin)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error hashing transaction pin"))
		return
	}

	// Update the user's transaction pin in the database
	err = db.UpdateTransactionPin(user.ID, transactionPin)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error seeting transaction pin"))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(nil, "Transaction pin set successfully"))

}

func UpdateTransactionPin(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	// Extract the username from the context
	username, ok := r.Context().Value("username").(string)
	if !ok || username == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Unathorized missing username"))
		return
	}

	// Decode the JSON request body
	var TransactionPinBody UpdateTransactionPinBody
	if err := json.NewDecoder(r.Body).Decode(&TransactionPinBody); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid request body"))
		return
	}
	defer r.Body.Close()

	// Get the transaction pin from the request body
	oldPin := TransactionPinBody.OldTransactionPin
	newPin := TransactionPinBody.NewTransactionPin

	userId, err := strconv.Atoi(username)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid user id"))
		return
	}

	// Fetch the user by username
	user, err := db.GetUserbyId(userId)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error fetching user"))
		return
	}

	match := CheckPasswordHash(oldPin, user.TransactionPin)

	if !match {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid transaction pin"))
		return
	}

	// Hash the transaction pin before saving it
	hashedPin, err := HashPassword(newPin)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error hashing transaction pin"))
		return
	}

	// Update the user's transaction pin in the database
	err = db.UpdateTransactionPin(user.ID, hashedPin)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error updating transaction pin"))
		return
	}

	// Return success response
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(nil, "Transaction pin set successfully"))

}
