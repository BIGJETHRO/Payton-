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
	w.Header().Set("Content-Type", "application/json")

	users, err := db.GetUser()
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Unable to parse username"))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(users, "Successfully fetched user bank details"))

}

func GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	// Retrieve the username from context
	w.Header().Set("Content-Type", "application/json")

	username, ok := r.Context().Value("username").(string)
	if !ok || username == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Missing username in context"))
		return
	}

	userId, err := strconv.Atoi(username)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid user id"))
		return
	}

	// Fetch user from the database by username (or email, depending on your logic)
	us, err := db.GetUserbyId(userId)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error fetching user"))
		return
	}

	// Prepare the response payload
	responsePayload := map[string]interface{}{

		"user": map[string]interface{}{
			"fullname":       us.Fullname,
			"phone":          us.Phone,
			"wallet":         us.Wallet,
			"email":          us.Email,
			"verified_email": us.Verified,
			"user_tag":       us.UserTag,
			"pin_set":        us.PinSet,
			"bank_set":       us.BankSet,
			"id":             us.ID,
		},
	}

	// Set response headers and send the response
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(responsePayload, "Successfully fetched user bank details"))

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
