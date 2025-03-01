package auth

import (
	"app/db"
	"app/helper"
	"log"

	structs "app/struct"
	"encoding/json"
	"net/http"
	"strconv"
)

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

func LoginUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var data LoginRequest
	// Decode the JSON request body into the struct
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error decoding user data"))
		return
	}
	defer r.Body.Close()

	// ESCAPE STRINGS FROM PASSWORD AND EMAIL
	data.Email = helper.FormatAndEscape(data.Email)
	data.Password = helper.FormatAndEscape(data.Password)

	user, err := db.GetUserbyEmail(data.Email)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("User does not exist"))
		return
	}

	if !user.Verified {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("User is not verified"))
		return
	}

	var bank interface{}
	bankDetails, err := db.GetUserBankDetails(user.ID)
	if err != nil {
		// If there's an error, set bank to nil
		bank = nil
	} else {
		// Dereference the pointer to access the actual slice
		if len(*bankDetails) > 0 {
			// If no error, return the first element of the bank details array
			bank = (*bankDetails)[0]
		} else {
			// If the slice is empty, set bank to nil
			bank = nil
		}
	}

	match := CheckPasswordHash(data.Password, user.Password)
	if match {
		// Check for deviceId in the headers
		deviceID := r.Header.Get("deviceId")

		// If deviceId is present, try to update it in the database
		if deviceID != "" {
			log.Println("Received request with deviceId:", deviceID)
			err := db.UpdateUserDeviceID(user.Email, deviceID)
			if err != nil {
				// Only log the error, don't interrupt the authentication process
				log.Println("Error updating user token with deviceId:", deviceID, "Error:", err)
			}
		} else {
			// Just log that no deviceId was provided, but continue the login process
			log.Println("No deviceId provided in request headers for user:", user.Email)
		}

		strUserId := strconv.Itoa(user.ID)
		token, err := CreateToken(strUserId)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error creating token"))
			return
		}

		responsePayload := map[string]interface{}{
			"user": map[string]interface{}{
				"id":             user.ID,
				"fullname":       user.Fullname,
				"phone":          user.Phone,
				"wallet":         user.Wallet,
				"email":          user.Email,
				"verified_email": user.Verified,
				"user_tag":       user.UserTag,
				"pin_set":        user.PinSet,
				"bank_set":       user.BankSet,
				"bank":           bank,
			},
			"token": token,
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(structs.StructureResponse(responsePayload, "Successfully signed in"))
		return
	} else {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid password"))
		return
	}
}
