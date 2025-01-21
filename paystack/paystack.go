package paystack

import (
	"app/models"
	"net/http"

	"github.com/rpip/paystack-go"
)

type RecipientDetails struct {
	Type          string                 `json:"type"`
	Name          string                 `json:"name"`
	Description   string                 `json:"description"`
	AccountNumber string                 `json:"account_number"`
	BankCode      string                 `json:"bank_code"`
	Currency      string                 `json:"currency"`
	MetaData      map[string]interface{} `json:"meta_data"`
}

type BankDetails struct {
	BankCode      string `json:"bank_code"`
	AccountNumber string `json:"account_number"`
}

var client *paystack.Client

func InitPaystackClient() error {

	// Select DSN based on environment
	client = paystack.NewClient(models.PaystackSecretKey, http.DefaultClient)

	return nil
}

func CreateTransferRecipient(request RecipientDetails) (*paystack.TransferRecipient, error) {

	recipient := &paystack.TransferRecipient{
		Type:          request.Type,
		Name:          request.Name,
		AccountNumber: request.AccountNumber,
		BankCode:      request.BankCode,
		Currency:      request.Currency,
		Metadata:      request.MetaData,
	}

	recipient, err := client.Transfer.CreateRecipient(recipient)

	if err != nil {
		return nil, err
	}

	return recipient, nil

}

func TransactionInitialize() (*paystack.Response, error) {

	recipient := paystack.TransactionRequest{
		Email:    "jaycass50@gmail.com",
		Currency: "NGN",
		Amount:   500.0,
	}

	response, err := client.Transaction.Initialize(&recipient)

	if err != nil {
		return nil, err
	}

	return &response, nil

}

func BankList() (*paystack.BankList, error) {

	bankLists, error := client.Bank.List()

	if error != nil {
		return nil, error
	}

	return bankLists, nil

}

func ResolveAccount(resolveDetails BankDetails) (*paystack.Response, error) {
	response, err := client.Bank.ResolveAccountNumber(resolveDetails.AccountNumber, resolveDetails.BankCode)

	if err != nil {
		return nil, err

	}

	return &response, nil
}

func InitiateTransfer(recipient, reason string, amount int) (*paystack.Transfer, error) {

	req := &paystack.TransferRequest{
		Source:    "balance",
		Currency:  "NGN",
		Reason:    reason,
		Recipient: recipient, // Replace with recipient's transfer recipient ID
		Amount:    float32(amount),
	}

	response, err := client.Transfer.Initiate(req)

	if err != nil {
		return nil, err
	}

	return response, nil

}

func GetTransferDetails(id string) (*paystack.Transfer, error) {

	response, err := client.Transfer.Get(id)

	if err != nil {
		return nil, err
	}

	return response, nil

}

func ListTransfers() (*paystack.TransferList, error) {
	response, err := client.Transfer.List()

	if err != nil {
		return nil, err
	}

	return response, nil
}

func ListTransfersPaginated(page int) (*paystack.TransferList, error) {
	response, err := client.Transfer.ListN(50, page)

	if err != nil {
		return nil, err
	}

	return response, nil
}

func FinalizeTransfer(code string, otp *string) (*paystack.Response, error) {

	response, err := client.Transfer.Finalize(code, *otp)

	if err != nil {
		return nil, err
	}

	return &response, nil

}

func DisableOTP() (*paystack.Response, error) {
	response, err := client.Transfer.DisableOTP()

	if err != nil {
		return nil, err
	}

	return &response, nil

}

func FinalizeOTPDisable(otp string) (*paystack.Response, error) {

	response, err := client.Transfer.FinalizeOTPDisable(otp)

	if err != nil {
		return nil, err
	}

	return &response, nil
}

func EnableOTP() (*paystack.Response, error) {

	response, err := client.Transfer.EnableOTP()

	if err != nil {
		return nil, err
	}

	return &response, nil
}
