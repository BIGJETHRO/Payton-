package auth

import (
	"app/db"
	"app/mail"
	structs "app/struct"
	"encoding/json"
	"net/http"
)

type PageData struct {
	Token string
	Error string
}

type ResetMail struct {
	Email string `json:"email" validate:"required,email"`
}

type ResetPasswordBody struct {
	Password        string `json:"password" validate:"required,min=8,max=72,containsany=!@#$%^&*,containsany=ABCDEFGHIJKLMNOPQRSTUVWXYZ,containsany=0123456789"`
	ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=Password"`
	Token           string `json:"token" validate:"required"`
	Email           string `json:"email" validate:"required,email,max=255"`
}

// RequestPasswordReset handles the forgot password request
func RequestPasswordReset(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var user ResetMail
	// Decode the JSON request body into the struct
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error decoding body"))
		return
	}

	// Check if user exists
	exists, err := db.EmailExists(user.Email)
	if err != nil {
		StructureResponse("An error occured", "400", err.Error(), "", w)
		return
	}
	if !exists {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Email does not exist"))
		return
	}

	//Generate request token for password reset
	token, err := generateOTP()
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error generating otp token"))
		return
	}

	// Store the token in the database
	err = db.StoreResetToken(user.Email, token)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error storing token"))
		return
	}

	mail.ResetMail(user.Email, token)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(nil, "Email sent"))

}

func SetPassword(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var pinBody ResetPasswordBody

	if err := json.NewDecoder(r.Body).Decode(&pinBody); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid request body"))
		return
	}
	defer r.Body.Close()

	token := pinBody.Token
	password := pinBody.Password
	confirmPassword := pinBody.ConfirmPassword
	email := pinBody.Email

	// Check if the passwords match
	if confirmPassword != password {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Passwords do not match"))
		return
	}

	// Hash the password
	hashedPassword, err := HashPassword(password)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error hashing password"))
		return
	}

	err = db.ResetPassword(email, token, hashedPassword)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error resetting password"))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(nil, "Password changed successfully"))

}

func DeleteUser(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	w.Header().Set("Content-Type", "application/json")

	email := r.FormValue("email")

	//CHECK IF USER EMAIL EXISTS

	exists, err := db.EmailExists(email)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error finding user"))
		return
	}
	if exists {

		rep, err := db.DeleteUser(email)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error deleting user"))
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(structs.StructureResponse(rep, "User deleted successfully"))

	} else {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("User with this email does not exist"))
		return
	}

}
