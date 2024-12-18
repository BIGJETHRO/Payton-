package auth

import (
	"app/db"
	"app/mail"
	structs "app/struct"
	"encoding/hex"
	"encoding/json"
	"io"
	"math/rand"
	"net/http"
)

// User model
// type User struct {
// 	ID          uint
// 	Email       string
// 	Password    string
// 	Token       string
// 	TokenExpiry time.Time
// }

type PageData struct {
	Token string
	Error string
}

type ResetPinBody struct {
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
	Token           string `json:"token"`
	Email           string `json:"email`
}

func generateResetToken() (string, error) {
	// Generate a random 32-byte token
	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		return "", err
	}
	return hex.EncodeToString(token), nil
}

// RequestPasswordReset handles the forgot password request
func RequestPasswordReset(w http.ResponseWriter, r *http.Request) {
	var user structs.UserData
	// Decode the JSON request body into the struct
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		StructureResponse("Unable to decode JSON request body", "400", "true", "", w)
		return
	}

	//CHECKING IF THE EMAIL FIELDS ARE EMPTY
	if user.Email == "" {
		StructureResponse("Empty email field", "400", "true", "", w)
		return
	}

	// Check if user exists
	exists, err := db.EmailExists(user.Email)
	if err != nil {
		StructureResponse("An error occured", "400", err.Error(), "", w)
		return
	}
	if !exists {
		StructureResponse("Email does not exist", "400", "Email does not exist", "", w)
		return
	}

	//Generate request token for password reset
	token, err := generateOTP("")
	if err != nil {
		StructureResponse("An error occured", "400", err.Error(), "", w)
		return
	}

	// Store the token in the database
	err = db.StoreResetToken(user.Email, token)
	if err != nil {
		StructureResponse("An error occured", "400", err.Error(), "", w)
		return
	}

	mail.ResetMail(user.Email, token)

	StructureResponse("Email Sent", "200", "false", "", w)

}

func SetPassword(w http.ResponseWriter, r *http.Request) {

	var pinBody ResetPinBody

	if err := json.NewDecoder(r.Body).Decode(&pinBody); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	token := pinBody.Token
	password := pinBody.Password
	confirmPassword := pinBody.ConfirmPassword
	email := pinBody.Email

	// Check if the passwords match
	if confirmPassword != password {
		http.Error(w, "Passwords do not match", http.StatusBadRequest)
		return
	}

	// Hash the password
	hashedPassword, err := HashPassword(password)
	if err != nil {
		http.Error(w, "Error hashing password", http.StatusInternalServerError)
		return
	}

	err = db.ResetPassword(email, token, hashedPassword)
	if err != nil {
		http.Error(w, "Error resetting password: "+err.Error(), http.StatusInternalServerError)
		return
	}

	StructureResponse("Password Changed Successfully", "200", "false", "", w)

}

func DeleteUser(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

	email := r.FormValue("email")

	//CHECK IF USER EMAIL EXISTS

	exists, err := db.EmailExists(email)
	if err != nil {
		StructureResponse("An error occured", "400", err.Error(), "", w)
		return
	}
	if exists {

		rep, _ := db.DeleteUser(email)
		io.WriteString(w, rep)

	} else {
		StructureResponse("This email does not exist", "400", "true", "", w)
		return
	}

}
