package controller

import (
	"app/db"
	"app/helper"
	"encoding/json"
	"io"
	"net/http"
)

type UpdateWalletRequest struct {
	
	Amount string `json:"amount"`
	Stat   string `json:"stat"`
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


	amount := req.Amount
	stat := req.Stat
	
	date := helper.GetDate()
	time := helper.GetTime()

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

		err := db.UpdateWallet(username, amount)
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
			Amount:  "₦" + amount,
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
