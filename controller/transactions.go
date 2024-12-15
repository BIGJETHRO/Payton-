package controller

import (
	"app/db"
	"io"
	"net/http"
)

type Transaction12 struct {
	IconUrl string `json:"icon_url"`
	Title   string `json:"title"`
	Date    string `json:"date"`
	Time    string `json:"time"`
	Amount  string `json:"amount"`
	Status  string `json:"status"`
}


func GetTrans(w http.ResponseWriter, r *http.Request) {
	username, ok := r.Context().Value("username").(string)
	if !ok || username == "" {
		http.Error(w, "Unauthorized: missing username in context", http.StatusUnauthorized)
		return
	}
	resp, err := db.GetTransactions(username)
	if err != nil {
		io.WriteString(w, err.Error())
		return
	}

	io.WriteString(w, string(resp))
}

func TransApprove(w http.ResponseWriter, r *http.Request) {
	username, ok := r.Context().Value("username").(string)
	if !ok || username == "" {
		http.Error(w, "Unauthorized: missing username in context", http.StatusUnauthorized)
		return
	}
	resp, err := db.TransApprove(username)
	if err != nil {
		io.WriteString(w, err.Error())
		return
	}

	io.WriteString(w, string(resp))
}

func GetWalletTrans(w http.ResponseWriter, r *http.Request) {
	username, ok := r.Context().Value("username").(string)
	if !ok || username == "" {
		http.Error(w, "Unauthorized: missing username in context", http.StatusUnauthorized)
		return
	}
	resp, err := db.GetWalletTransactions(username)
	if err != nil {
		w.WriteHeader(204)
		io.WriteString(w, err.Error())
		return
	}

	io.WriteString(w, string(resp))
}
