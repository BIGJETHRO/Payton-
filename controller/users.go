package controller

import (
	"app/db"
	"app/helper"
	structs "app/struct"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
)

type UpdateWalletRequest struct {
	Amount string `json:"amount"`
	Stat   string `json:"status"`
}

func StructureResponse(message, status, error1 string, data interface{}, writer http.ResponseWriter) {
	data21 := &structs.UserResponse{
		Message:  message,
		Status:   status,
		Error:    error1,
		UserData: data,
	}
	//STORING STRUCT INTO USER BYTE SLICE
	us_bs, _ := json.Marshal(data21)
	//CONVERTING STATUS CODE TO INT
	statu, _ := strconv.Atoi(status)
	//WRITING THE STATUS CODE TO THE HEADER
	writer.WriteHeader(statu)
	//WRITING BACK THE RESPONSE DATA
	io.WriteString(writer, string(us_bs))

}

func Users(w http.ResponseWriter, r *http.Request) {

	users, err := db.GetUser()
	if err != nil {
		io.WriteString(w, string(err.Error()))
		return
	}
	bs, err := json.Marshal(users)
	if err != nil {
		io.WriteString(w, string(err.Error()))
		return
	}

	io.WriteString(w, string(bs))

}

func GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	// Retrieve the username from context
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

	// Fetch user from the database by username (or email, depending on your logic)
	us, err := db.GetUserbyId(userId)
	if err != nil {
		// Handle database error
		StructureResponse("An error occurred while fetching the user", "400", err.Error(), "", w)
		return
	}

	// Prepare the response payload
	responsePayload := map[string]interface{}{
		"message": "User retrieved successful",
		"status":  true,
		"user": map[string]interface{}{
			"fullname":       us.Fullname,
			"phone":          us.Phone,
			"wallet":         us.Wallet,
			"email":          us.Email,
			"verified_email": us.Verified,
			"user_tag":       us.UserTag,
			"pin_set":        us.PinSet,
		},
	}

	// Set response headers and send the response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(responsePayload); err != nil {
		// Handle encoding error
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

func UpdateWallet(w http.ResponseWriter, r *http.Request) {
	username, ok := r.Context().Value("username").(string)
	if !ok || username == "" {
		http.Error(w, "Unauthorized: missing username in context", http.StatusUnauthorized)
		return
	}
	var req UpdateWalletRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		io.WriteString(w, "Unable to decode JSON request body")
		w.WriteHeader(400)
		return
	}

	userId, err := strconv.Atoi(username)
	if err != nil {
		http.Error(w, "Invalid user ID format", http.StatusBadRequest)
		return
	}

	amount := req.Amount
	stat := req.Stat

	date := helper.GetDate()
	time := helper.GetTime()

	trans_stat := ""

	if stat != "000" {
		trans_stat = "Declined"
		trans := &db.Transaction{
			IconUrl: "assets/images/wallet.png",
			Title:   "Wallet TopUp",
			Date:    date,
			Time:    time,
			Amount:  "₦" + amount,
			Status:  trans_stat,
			User:    username,
		}
		err := db.SetWallets(trans)
		if err != nil {
			io.WriteString(w, err.Error())
			w.WriteHeader(400)
			return
		}
	} else {

		err := db.UpdateWallet(userId, amount)
		if err != nil {
			io.WriteString(w, "error updating wallet balance")
			w.WriteHeader(202)
		}
		trans_stat = "Approved"
		trans := &db.Transaction{
			IconUrl: "assets/images/wallet.png",
			Title:   "Wallet TopUp",
			Date:    date,
			Time:    time,
			Amount:  amount,
			Status:  trans_stat,
			User:    username,
		}
		err1 := db.SetWallets(trans)
		if err1 != nil {
			io.WriteString(w, err1.Error())
			return
		} else {
			io.WriteString(w, "wallet topup successful")
			w.WriteHeader(200)
		}
	}
}
