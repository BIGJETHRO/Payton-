package auth

import (
	"app/db"
	"app/helper"
	"app/mail"
	structs "app/struct"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strconv"
)

type SignUpRequest struct {
	Fullname string `json:"fullname" validate:"required"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
	Phone    string `json:"phone" validate:"required"`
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

func generateOTP() (string, error) {
	// Generate a random 6-digit OTP
	otp := fmt.Sprintf("%04d", rand.Intn(10000))
	return otp, nil
}

func RegisterUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var user SignUpRequest
	// Decode the JSON request body into the struct
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error decoding user data"))
		return
	}

	// Hash the password
	hash, _ := HashPassword(user.Password)

	// // Escape input fields
	// user.Fullname = helper.FormatAndEscape(user.Fullname)
	// user.Email = helper.FormatAndEscape(user.Email)
	user.Password = hash
	//user.Phone = helper.FormatAndEscape(user.Phone)

	// Check if the email already exists
	exists, err := db.EmailExists(user.Email)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error checking user"))
		return
	}
	if exists {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Email already exists"))
		return
	}

	// Generate a unique user_tag based on Email and Fullname
	tag := helper.GenerateUserTag(user.Email, user.Fullname)

	// Save the user to the database
	err1 := db.SetUser(&structs.UserData{
		Email:    user.Email,
		Password: user.Password,
		Phone:    user.Phone,
		Fullname: user.Fullname,
		UserTag:  tag,
	})
	if err1 != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error creating user"))
		return
	}

	// Generate OTP code
	otp, _ := generateOTP()
	// Send OTP mail to the user's email
	mail.OtpMail(user.Email, otp)
	// Store OTP pin in the database
	db.StoreOTP(user.Email, otp)

	user.Password = ""

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(user, "Successfully created user"))

}

func VerifyOtp(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	email := r.Header.Get("email")
	otp := r.Header.Get("otp")

	storedOTP, err := db.GetOTP(email)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse(err.Error()))
		return
	}
	if storedOTP != otp {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid OTP"))
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(nil, "Account Verified Successfully"))
}
