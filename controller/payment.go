package controller

import (
	"app/controller/auth"
	"app/db"
	"app/helper"
	"app/mail"
	"app/paystack"
	structs "app/struct"
	"encoding/json"
	"net/http"
	"strconv"
)

type BankDetailsRequest struct {
	AccountNumber  string `json:"account_number" validate:"required"`
	AccountName    string `json:"account_name" validate:"required"`
	BankCode       string `json:"bank_code" validate:"required"`
	TransactionPin string `json:"transaction_pin" validate:"required,len=4,numeric"`
	BankName       string `json:"bank_name" validate:"required"`
}

type OtpDisableRequest struct {
	Otp string `json:"otp" validate:"required"`
}

type WithdrawMoneyRequest struct {
	Amount         int    `json:"amount" validate:"required,gt=0,lte=10000000"` // max 10M
	TransactionPin string `json:"transaction_pin" validate:"required,len=4,numeric"`
}
type ValidateBankDetailsRequest struct {
	BankCode      string `json:"bank_code" validate:"required"`
	AccountNumber string `json:"account_number" validate:"required,min=10,max=13"`
}

func FetchBanks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	response, err := paystack.BankList()

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error fetching banks: " + err.Error()))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(response.Values, "Successfully fetched banklist"))

}

func DisableOTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	response, err := paystack.DisableOTP()

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error disabling otp: " + err.Error()))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(response, "Successfully disabled otp"))

}

func InitiateTransfer(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	response, err := paystack.TransactionInitialize()

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error disabling otp: " + err.Error()))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(response, "Successfully initiated transfer"))

}

func DisableOTPConfirmation(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var OTP OtpDisableRequest
	if err := json.NewDecoder(r.Body).Decode(&OTP); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid request body"))
		return
	}
	response, err := paystack.FinalizeOTPDisable(OTP.Otp)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error deactivated otp: " + err.Error()))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(response, "Successfully deactivated otp request"))

}

func VerifyAccountDetails(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var bankDetails ValidateBankDetailsRequest
	if err := json.NewDecoder(r.Body).Decode(&bankDetails); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid request format" + err.Error()))
		return
	}

	defer r.Body.Close()

	response, err := paystack.ResolveAccount(paystack.BankDetails{
		BankCode:      bankDetails.BankCode,
		AccountNumber: bankDetails.AccountNumber,
	})

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error verifying bank details"))

		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(response, "Account details successfully verified"))

}

func FetchUserBankDetails(w http.ResponseWriter, r *http.Request) {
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
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Unable to parse username"))
		return
	}

	response, err := db.GetUserBankDetails(userId)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error fetching user bank details " + err.Error()))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(response, "Successfully fetched user bank details"))

}

func CreateRecipient(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	username, ok := r.Context().Value("username").(string)

	if !ok || username == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Missing username in context"))
		return
	}

	var recipientBody BankDetailsRequest
	if err := json.NewDecoder(r.Body).Decode(&recipientBody); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid request body"))
		return
	}

	defer r.Body.Close()

	userId, err := strconv.Atoi(username)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid userid formet"))
		return
	}

	user, err := db.GetUserbyId(userId)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error getting user"))
		return

	}

	match := auth.CheckPasswordHash(recipientBody.TransactionPin, user.TransactionPin)

	if !match {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid transaction pin"))
		return
	}

	response, err := db.ConfirmBankDetialsExist(recipientBody.AccountNumber, recipientBody.BankCode, userId)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid recipient details"))
		return
	}
	if *response {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Recipient bank details already exist"))
		return
	}

	recipient, err := paystack.CreateTransferRecipient(paystack.RecipientDetails{
		Name:          recipientBody.AccountName,
		Type:          "nuban",
		AccountNumber: recipientBody.AccountNumber,
		BankCode:      recipientBody.BankCode,
		Currency:      "NGN",
	})

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error formatting transfer recipient " + err.Error()))
		return
	}
	var userBankDetails structs.UserBankDetails
	userBankDetails.AccountName = recipientBody.AccountName
	userBankDetails.AccountNumber = recipientBody.AccountNumber
	userBankDetails.BankCode = recipientBody.BankCode
	userBankDetails.UserId = userId
	userBankDetails.RecipientId = recipient.RecipientCode
	userBankDetails.BankName = recipientBody.BankName

	err = db.CreateUserBankDetails(&userBankDetails)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error creating user bank details" + err.Error()))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(userBankDetails, "Recipient created successfully"))

}

func WithdrawMoney(w http.ResponseWriter, r *http.Request) {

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
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid userid formet"))
		return
	}

	var withdrawRequest WithdrawMoneyRequest
	if err := json.NewDecoder(r.Body).Decode(&withdrawRequest); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid request body"))
		return
	}

	defer r.Body.Close()

	user, err := db.GetUserbyId(userId)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Unable to get user"))
		return
	}

	match := auth.CheckPasswordHash(withdrawRequest.TransactionPin, user.TransactionPin)

	if !match {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid transaction pin"))
		return
	}

	// Get the user's bank details
	bankDetails, err := db.GetUserBankDetails(user.ID)
	if err != nil || len(*bankDetails) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Unable to get user bank details"))
		return
	}

	// Initiate transfer using Paystack
	paystack_response, err := paystack.InitiateTransfer((*bankDetails)[0].RecipientId, "Withdrawal", withdrawRequest.Amount)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to initiate transfer " + err.Error()))
		return
	}

	if paystack_response.Status != "pending" && paystack_response.Status != "success" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Transfer failed"))
		return
	}

	err = db.UpdateBalance(user.Email, strconv.Itoa(withdrawRequest.Amount))

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failure to update balance"))
		return
	}

	date := helper.GetDate()
	time := helper.GetTime()
	reqID := paystack_response.TransferCode
	image := "assets/images/transfer.svg"

	trans := &db.Transaction{
		IconUrl:       image,
		Title:         "Withdrawal",
		Date:          date,
		Time:          time,
		Amount:        strconv.Itoa(withdrawRequest.Amount),
		Status:        "Pending",
		TransactionId: reqID,
		User:          username,
		Service:       "Transfer",
	}

	err = db.SetTransaction(trans)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Failed to set transaction"))
		return
	}

	response := map[string]interface{}{
		"amount":           withdrawRequest.Amount,
		"status":           "pending",
		"phone":            user.Phone,
		"email":            user.Email,
		"product_name":     "Transfer",
		"transaction_id":   reqID,
		"transaction_date": date + " " + time,
	}
	mail.TransactionMail(user.Fullname, strconv.Itoa(withdrawRequest.Amount), "", "", user.Email)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(response, "Successfully processed transaction"))

}
