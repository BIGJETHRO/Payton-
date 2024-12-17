package auth

import (
	"app/db"
	"app/helper"
	structs "app/struct"
	"encoding/json"
	"net/http"
	"strconv"
)

func LoginUser(w http.ResponseWriter, r *http.Request) {
	var data structs.UserData
	// Decode the JSON request body into the struct
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		StructureResponse("Unable to decode JSON request body", "400", "true", "", w)
		return
	}

	//CHECKING IF THE EMAIL AND PASSWORD FIELDS ARE EMPTY
	if data.Email == "" {
		StructureResponse("Empty email field", "400", "true", "", w)
		return
	}
	if data.Password == "" {
		StructureResponse("Empty password field", "400", "true", "", w)
		return
	}

	//ESCAPE STRINGS FROM PASSWORD AND EMAIL
	data.Email = helper.FormatAndEscape(data.Email)
	data.Password = helper.FormatAndEscape(data.Password)

	user, err := db.GetUserbyEmail(data.Email)

	if err != nil {
		StructureResponse("User does not exist", "400", "true", "", w)
		return
	}

	match := CheckPasswordHash(data.Password, user.Password)

	if match {
		strUserId := strconv.Itoa(user.ID)
		token, err := CreateToken(strUserId)
		if err != nil {
			StructureResponse("An error occurred while creating token", "400", err.Error(), "", w)
			return
		}

		responsePayload := map[string]interface{}{
			"message": "User login successful",
			"status":  true,
			"user": map[string]interface{}{
				"id":             user.ID,
				"fullname":       user.Fullname,
				"phone":          user.Phone,
				"wallet":         user.Wallet,
				"email":          user.Email,
				"verified_email": user.Verified,
				"user_tag":       user.UserTag,
				"pin_set":        user.PinSet,
			},
			"token": token,
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(responsePayload)

		return
	} else {
		StructureResponse("Invalid password", "400", "true", "", w)
		return
	}

}
