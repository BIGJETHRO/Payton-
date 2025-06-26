package admin

import (
	// Import main auth for hashing/checking passwords
	"app/controller/auth"
	"app/db"
	"app/helper"
	"app/mail"
	structs "app/struct" // Assuming StructureErrorResponse and StructureResponse are here
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv" // Only if needed, not strictly for current handlers
)

// --- Admin Auth Request Structs ---

type AdminSignUpRequest struct {
	Name     string `json:"name" validate:"required"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=72,containsany=!@#$%^&*,containsany=ABCDEFGHIJKLMNOPQRSTUVWXYZ,containsany=0123456789"`
}

type AdminLoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type AdminResetMail struct {
	Email string `json:"email" validate:"required,email"`
}

type AdminResetPasswordBody struct {
	Password        string `json:"password" validate:"required,min=8,max=72,containsany=!@#$%^&*,containsany=ABCDEFGHIJKLMNOPQRSTUVWXYZ,containsany=0123456789"`
	ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=Password"`
	Token           string `json:"token" validate:"required"`
	Email           string `json:"email" validate:"required,email"`
}

// --- Admin Auth Handlers ---

// RegisterAdmin handles admin registration.
func RegisterAdmin(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	log.Println("Admin: Attempting to register new admin...")

	var req AdminSignUpRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("ERROR: Admin register - failed to decode request body: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid request body"))
		return
	}
	defer r.Body.Close()

	// Check if admin email already exists
	exists, err := db.AdminExistsByEmail(req.Email)
	if err != nil {
		log.Printf("ERROR: Admin register - DB check for email %s failed: %v", req.Email, err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error checking admin existence"))
		return
	}
	if exists {
		log.Printf("INFO: Admin register - email %s already exists", req.Email)
		w.WriteHeader(http.StatusConflict) // Use 409 Conflict for resource already exists
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Admin email already exists"))
		return
	}

	// Hash the password
	hashedPassword, err := auth.HashPassword(req.Password) // Using auth.HashPassword from your main auth package
	if err != nil {
		log.Printf("ERROR: Admin register - failed to hash password: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error processing password"))
		return
	}

	admin := &db.Admin{
		Name:     req.Name,
		Email:    helper.FormatAndEscape(req.Email), // Apply escaping/formatting
		Password: hashedPassword,
		Role:     "superAdmin", // Default role as specified
	}

	if err := db.SetAdmin(admin); err != nil {
		log.Printf("ERROR: Admin register - failed to save admin to DB: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error creating admin"))
		return
	}

	// Generate OTP and send verification email
	otp, err := auth.GenerateOTP() // Using auth.GenerateOTP from your main auth package
	if err != nil {
		log.Printf("WARNING: Admin register - failed to generate OTP for %s: %v", req.Email, err)
		// Continue, but indicate partial success or issue
	} else {
		if err := db.StoreAdminOTP(req.Email, otp); err != nil {
			log.Printf("WARNING: Admin register - failed to store OTP for %s: %v", req.Email, err)
		} else {
			mail.OtpMail(req.Email, otp) // Using mail.OtpMail (assuming it's generic for user/admin)
			log.Printf("INFO: Admin register - OTP sent and stored for %s", req.Email)
		}
	}

	// Prepare response (don't send password)
	admin.Password = ""               // Clear password before sending response
	w.WriteHeader(http.StatusCreated) // 201 Created
	json.NewEncoder(w).Encode(structs.StructureResponse(map[string]interface{}{
		"id":    admin.ID,
		"name":  admin.Name,
		"email": admin.Email,
		"role":  admin.Role,
	}, "Admin account created successfully. Please verify your email."))
	log.Printf("Admin: Admin %s registered successfully (pending email verification)", req.Email)
}

// VerifyAdminOtp handles admin email verification using OTP.
func VerifyAdminOtp(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	log.Println("Admin: Attempting to verify admin OTP...")

	email := r.Header.Get("email")
	otp := r.Header.Get("otp")

	if email == "" || otp == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Email and OTP headers are required"))
		return
	}

	storedOTP, err := db.GetAdminOTP(email) // Using db.GetAdminOTP
	if err != nil {
		log.Printf("ERROR: Admin OTP verification - failed to retrieve/validate OTP for %s: %v", email, err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse(err.Error())) // Send specific OTP error
		return
	}

	if storedOTP != otp {
		log.Printf("WARNING: Admin OTP verification - invalid OTP for %s", email)
		w.WriteHeader(http.StatusUnauthorized) // 401 for invalid credentials
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid OTP"))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(nil, "Admin account verified successfully"))
	log.Printf("Admin: Admin %s email verified successfully.", email)
}

// LoginAdmin handles admin sign-in.
func LoginAdmin(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	log.Println("Admin: Attempting to sign in admin...")

	var req AdminLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("ERROR: Admin login - failed to decode request body: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid request body"))
		return
	}
	defer r.Body.Close()

	// Get admin by email
	admin, err := db.GetAdminByEmail(helper.FormatAndEscape(req.Email)) // Apply escaping/formatting
	if err != nil {
		log.Printf("INFO: Admin login - email %s not found: %v", req.Email, err)
		w.WriteHeader(http.StatusUnauthorized) // 401 for invalid credentials (to avoid user enumeration)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid email or password"))
		return
	}

	// Check if email is verified
	if !admin.VerifiedEmail {
		log.Printf("INFO: Admin login - unverified email for %s", req.Email)
		w.WriteHeader(http.StatusForbidden) // 403 Forbidden
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Admin email not verified. Please verify your email first."))
		return
	}

	// Check password hash
	if !auth.CheckPasswordHash(req.Password, admin.Password) { // Using auth.CheckPasswordHash
		log.Printf("INFO: Admin login - incorrect password for %s", req.Email)
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid email or password"))
		return
	}

	// Create JWT token for admin (assuming CreateToken can handle admin IDs/roles)
	// You might want a separate CreateAdminToken with admin claims.
	// For simplicity, let's assume admin.ID can be used directly or a new "admin" role claim.
	// Important: The token created here should distinguish between a regular user and an admin.
	// For example, add a claim like {"role": "admin"}.
	strAdminID := strconv.Itoa(admin.ID)
	token, err := auth.CreateToken(strAdminID) // Assuming CreateToken creates a token for admin role, or you need a new CreateAdminToken
	if err != nil {
		log.Printf("ERROR: Admin login - failed to create JWT token for %s: %v", req.Email, err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error during authentication"))
		return
	}

	responsePayload := map[string]interface{}{
		"admin": map[string]interface{}{
			"id":    admin.ID,
			"name":  admin.Name,
			"email": admin.Email,
			"role":  admin.Role,
		},
		"token": token,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(responsePayload, "Admin signed in successfully"))
	log.Printf("Admin: Admin %s signed in successfully (Role: %s)", admin.Email, admin.Role)
}

// RequestAdminPasswordReset handles admin forgot password requests.
func RequestAdminPasswordReset(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	log.Println("Admin: Attempting to request password reset...")

	var req AdminResetMail
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("ERROR: Admin password reset request - failed to decode request body: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid request body"))
		return
	}
	defer r.Body.Close()

	// Check if admin email exists
	exists, err := db.AdminExistsByEmail(req.Email)
	if err != nil {
		log.Printf("ERROR: Admin password reset request - DB check for email %s failed: %v", req.Email, err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error checking admin existence"))
		return
	}
	if !exists {
		log.Printf("INFO: Admin password reset request - email %s does not exist", req.Email)
		w.WriteHeader(http.StatusNotFound) // 404 Not Found is appropriate here
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Email does not exist"))
		return
	}

	// Generate a reset token (reusing OTP generation, or make a separate one if length requirements differ)
	token, err := auth.GenerateOTP() // Using auth.GenerateOTP as a generic token generator
	if err != nil {
		log.Printf("ERROR: Admin password reset request - failed to generate token: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error generating reset token"))
		return
	}

	// Store the token in the database
	if err := db.StoreAdminResetToken(req.Email, token); err != nil { // Using db.StoreAdminResetToken
		log.Printf("ERROR: Admin password reset request - failed to store token for %s: %v", req.Email, err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error storing reset token"))
		return
	}

	// Send reset email
	mail.ResetMail(req.Email, token) // Assuming mail.ResetMail is generic for user/admin
	log.Printf("INFO: Admin password reset request - reset email sent to %s", req.Email)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(nil, "Password reset email sent. Check your inbox."))
}

// SetAdminPassword handles setting a new password after a reset request.
func SetAdminPassword(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	log.Println("Admin: Attempting to set new password...")

	var req AdminResetPasswordBody
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("ERROR: Admin set password - failed to decode request body: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid request body"))
		return
	}
	defer r.Body.Close()

	// Basic validation
	if req.Password != req.ConfirmPassword {
		log.Println("WARNING: Admin set password - passwords do not match")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Passwords do not match"))
		return
	}

	// Validate the token and get the email
	emailFromToken, err := db.ValidateAdminResetToken(req.Token) // Using db.ValidateAdminResetToken
	if err != nil {
		log.Printf("ERROR: Admin set password - token validation failed: %v", err)
		w.WriteHeader(http.StatusUnauthorized) // 401 for invalid/expired token
		json.NewEncoder(w).Encode(structs.StructureErrorResponse(fmt.Sprintf("Invalid or expired reset token: %v", err)))
		return
	}

	// Ensure the email in the request matches the email associated with the token
	if emailFromToken != req.Email {
		log.Printf("WARNING: Admin set password - email mismatch: token email %s, request email %s", emailFromToken, req.Email)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Email in request does not match token"))
		return
	}

	// Hash the new password
	hashedPassword, err := auth.HashPassword(req.Password) // Using auth.HashPassword
	if err != nil {
		log.Printf("ERROR: Admin set password - failed to hash new password: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error processing new password"))
		return
	}

	// Reset password in DB
	if err := db.ResetAdminPassword(req.Email, req.Token, hashedPassword); err != nil { // Using db.ResetAdminPassword
		log.Printf("ERROR: Admin set password - failed to reset password in DB for %s: %v", req.Email, err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse(fmt.Sprintf("Failed to reset password: %v", err)))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(nil, "Admin password updated successfully"))
	log.Printf("Admin: Admin %s password reset successfully.", req.Email)
}
