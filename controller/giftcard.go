package controller

import (
	"app/models"
	"io"
	"net/http"
)

func GetGiftCards(w http.ResponseWriter, r *http.Request) {



	resp, err := models.AllCards()
	if err != nil {
		io.WriteString(w, err.Error())
		return
	}


	io.WriteString(w, string(resp))
}
