package auth

import (
	"app/db"
	"encoding/json"
	"net/http"
	"strconv"
)

var TransactionPinBody struct {
	TransactionPin string `json:"transaction_pin,omit_empty"` //Optional
	// Optional field

}

func CreateTransactionPin(w http.ResponseWriter, r *http.Request) {

	username, ok := r.Context().Value("username").(string)
	if !ok || username == "" {
		http.Error(w, "Unauthorized: missing username in context", http.StatusUnauthorized)
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&TransactionPinBody); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return

	}
	defer r.Body.Close()

	print(username)

	userId, err := strconv.Atoi(username)
	if err != nil {
		http.Error(w, "Invalid user ID format", http.StatusBadRequest)
		return
	}

	transactionPin := TransactionPinBody.TransactionPin
	print(userId)

	user, err := db.GetUserbyId(userId)

	if err != nil {
		http.Error(w, "User not found "+err.Error(), http.StatusNotFound)
		return
	}

	if user.PinSet {
		http.Error(w, "Pin has already been set", http.StatusNotFound)
		return
	}

	transactionPin, err = HashPassword(transactionPin)

	if err != nil {
		http.Error(w, "Error hashing transaction pin", http.StatusInternalServerError)
		return
	}

	// Update the user's transaction pin in the database
	err = db.UpdateTransactionPin(user.ID, transactionPin)
	if err != nil {
		http.Error(w, "Error updating transaction pin", http.StatusInternalServerError)
		return
	}

	// Return success response
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Transaction pin created successfully",
	})

}

func UpdateTransactionPin(w http.ResponseWriter, r *http.Request) {
	// Extract the username from the context
	username, ok := r.Context().Value("username").(string)
	if !ok || username == "" {
		http.Error(w, "Unauthorized: missing username in context", http.StatusUnauthorized)
		return
	}

	// Decode the JSON request body
	var TransactionPinBody struct {
		TransactionPin string `json:"transaction_pin"`
		Password       string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&TransactionPinBody); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Get the transaction pin from the request body
	transactionPin := TransactionPinBody.TransactionPin
	password := TransactionPinBody.Password

	userId, err := strconv.Atoi(username)
	if err != nil {
		http.Error(w, "Invalid user ID format", http.StatusBadRequest)
		return
	}

	// Fetch the user by username
	user, err := db.GetUserbyId(userId)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	match := CheckPasswordHash(password, user.Password)

	if !match {
		http.Error(w, "Invalid password", http.StatusUnauthorized)
		return
	}

	// Hash the transaction pin before saving it
	hashedPin, err := HashPassword(transactionPin)
	if err != nil {
		http.Error(w, "Error hashing transaction pin", http.StatusInternalServerError)
		return
	}

	// Update the user's transaction pin in the database
	err = db.UpdateTransactionPin(user.ID, hashedPin)
	if err != nil {
		http.Error(w, "Error updating transaction pin", http.StatusInternalServerError)
		return
	}

	// Return success response
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Transaction pin updated successfully",
	})
}
