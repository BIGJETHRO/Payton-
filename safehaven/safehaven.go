package safehaven

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"time" // Import time for virtual account expiry
)

// Constants for SafeHaven API URLs and other fixed values
const (
	SafeHavenBaseURL              = "https://api.sandbox.safehavenmfb.com"
	GetServicesURLFormat          = SafeHavenBaseURL + "/vas/service/"
	GetServiceCategoriesURLFormat = SafeHavenBaseURL + "/vas/service/%s/service-categories"
	GetCategoryProductsURLFormat  = SafeHavenBaseURL + "/vas/service-category/%s/products"
	VerifyServiceURL              = SafeHavenBaseURL + "/vas/verify"
	PurchaseServiceURLFormat      = SafeHavenBaseURL + "/vas/pay/%s" // %s for type (airtime, data, cable, utility)
	CreateVirtualAccountURL       = SafeHavenBaseURL + "/virtual-accounts"
	DeleteVirtualAccountURLFormat = SafeHavenBaseURL + "/virtual-accounts/%s" // %s for virtual account ID
	Channel                       = "WEB"
	VirtualAccountDefaultValidFor = 3600 // 1 hour in seconds
	VirtualAccountAmountControl   = "OverPayment"
	VirtualAccountDefaultAmount   = 1000.00 // Default amount for virtual account, if not provided
	AIRTIME_SERVICE_ID            = "61e985180e69308aa37a7a94"
	DATA_SERVICE_ID               = "61e9854bbce8e444a497663e"
	CABLE_SERVICE_ID              = "61e9857bbce8e444a4976641"
	UTILITY_SERVICE_ID            = "61e985a3bce8e444a4976643"
)

var (
	SafeHavenAccessToken    string
	SafeHavenRefreshToken   string
	SafeHavenIbsClientID    string // Not used in this implementation based on the prompt, but keeping it as it was in your original code
	SafeHavenClientID       string
	DebitAccountNumber      string // Value gotten from constant or env
	SettlementBankCode      string // New env variable for settlement bank code
	SettlementAccountNumber string // New env variable for settlement account number
	SafeHavenCallbackURL    string // New env variable for virtual account callback URL
)

// --- Generic SafeHaven API Response structures ---
type SafeHavenResponse struct {
	StatusCode int         `json:"statusCode"`
	Message    string      `json:"message"`
	Data       interface{} `json:"data"`
	SessionId  string      `json:"sessionId"` // For verify responses
}

// Specific Data structures for responses (keep existing ones)
type ServiceCategory struct {
	ID            string `json:"_id"`
	Name          string `json:"name"`
	Identifier    string `json:"identifier"`
	Service       string `json:"service"`
	IsFixedAmount bool   `json:"isFixedAmount"`
	Description   string `json:"description"`
	LogoURL       string `json:"logoUrl"`
}

type CategoryProduct struct {
	Validity      string `json:"validity"`
	BundleCode    string `json:"bundleCode"`
	Amount        int    `json:"amount"` // It's a string in the given JSON, will parse as float later
	IsAmountFixed bool   `json:"isAmountFixed"`
}

type VerifiedPowerData struct {
	Reference     string  `json:"reference"`
	DiscoCode     string  `json:"discoCode"`
	VendType      string  `json:"vendType"`
	MeterNo       string  `json:"meterNo"`
	MinVendAmount float64 `json:"minVendAmount"`
	MaxVendAmount float64 `json:"maxVendAmount"`
	Outstanding   float64 `json:"outstanding"`
	DebtRepayment float64 `json:"debtRepayment"`
	Name          string  `json:"name"`
	Address       string  `json:"address"`
	OrderID       string  `json:"orderId"`
}

type VerifiedCableTVData struct {
	Status         string `json:"status"`
	Name           string `json:"name"`
	CustomerNumber string `json:"customernumber"`
}

type PurchaseServiceData struct {
	ClientID          string      `json:"clientId"`
	ServiceCategoryID string      `json:"serviceCategoryId"`
	Reference         string      `json:"reference"`
	Status            string      `json:"status"`
	Amount            float64     `json:"amount"`
	ID                string      `json:"id"`
	UtilityToken      string      `json:"utilityToken"` // For electricity
	MetaData          interface{} `json:"metaData"`     // For electricity
	Receiver          struct {
		Number         string `json:"number"`
		Distribution   string `json:"distribution"`
		VendType       string `json:"vendType"`
		Name           string `json:"name"`           // For cable, utility
		Address        string `json:"address"`        // For utility
		CustomerNumber string `json:"customerNumber"` // For cable
	} `json:"receiver"`
}

// SafeHavenVerifyRequestBody represents the request body for service verification.
type SafeHavenVerifyRequestBody struct {
	CategoryID   string `json:"serviceCategoryId"`
	EntityNumber string `json:"entityNumber"`
}

// BasePurchaseService holds common fields for all purchase requests.
type BasePurchaseService struct {
	ServiceCategoryID  string  `json:"serviceCategoryId"`
	Amount             float64 `json:"amount"` // Changed to float64 to align with JSON responses
	DebitAccountNumber string  `json:"debitAccountNumber"`
	Channel            string  `json:"channel"`
}

// AirtimePurchase represents the request body for airtime purchase.
type AirtimePurchase struct {
	BasePurchaseService
	PhoneNumber string `json:"phoneNumber"`
}

// DataPurchase represents the request body for data purchase.
type DataPurchase struct {
	BasePurchaseService
	PhoneNumber string `json:"phoneNumber"`
	BundleCode  string `json:"bundleCode"`
}

// CablePurchase represents the request body for cable TV purchase.
type CablePurchase struct {
	BasePurchaseService
	CardNumber string `json:"cardNumber"`
	BundleCode string `json:"bundleCode"`
}

// UtilityPurchase represents the request body for utility bill payment.
type UtilityPurchase struct {
	BasePurchaseService
	MeterNumber string `json:"meterNumber"`
	VendType    string `json:"vendType"` // PREPAID or POSTPAID
}

// --- Virtual Account Functions ---

// SettlementAccount holds bank details for settlement.
type SettlementAccount struct {
	BankCode      string `json:"bankCode"`
	AccountNumber string `json:"accountNumber"`
}

// CreateVirtualAccountRequest represents the request body for creating a virtual account.
type CreateVirtualAccountRequest struct {
	ValidFor          int               `json:"validFor"`
	CallbackURL       string            `json:"callbackUrl"`
	SettlementAccount SettlementAccount `json:"settlementAccount"`
	AmountControl     string            `json:"amountControl"`
	Amount            float64           `json:"amount,omitempty"` // Optional field
	ExternalReference string            `json:"externalReference"`
}

// CreateVirtualAccountResponseData represents the data field in a successful create virtual account response.
type CreateVirtualAccountResponseData struct {
	Reference      string  `json:"reference"`
	Status         string  `json:"status"`
	Amount         float64 `json:"amount"`
	ID             string  `json:"id"`
	VirtualAccount struct {
		AccountNumber     string `json:"accountNumber"`
		AccountName       string `json:"accountName"`
		Expiry            int    `json:"expiry"`
		ExternalReference string `json:"externalReference"`
	} `json:"virtualAccount"`
}

// DeleteVirtualAccountResponseData represents the data field in a successful delete virtual account response.
type DeleteVirtualAccountResponseData struct {
	Reference string `json:"reference"`
	Status    string `json:"status"`
	Message   string `json:"message"`
}

// SafeHavenWebhookData represents the structure of the SafeHaven virtual account transfer webhook
type SafeHavenWebhookData struct {
	Type string `json:"type"`
	Data struct {
		ID                           string      `json:"_id"`
		Client                       string      `json:"client"`
		VirtualAccount               string      `json:"virtualAccount"` // Virtual account ID
		SessionID                    string      `json:"sessionId"`
		NameEnquiryReference         string      `json:"nameEnquiryReference"`
		PaymentReference             string      `json:"paymentReference"`
		IsReversed                   bool        `json:"isReversed"`
		ReversalReference            string      `json:"reversalReference"`
		Provider                     string      `json:"provider"`
		ProviderChannel              string      `json:"providerChannel"`
		ProviderChannelCode          string      `json:"providerChannelCode"`
		DestinationInstitutionCode   string      `json:"destinationInstitutionCode"`
		CreditAccountName            string      `json:"creditAccountName"`
		CreditAccountNumber          string      `json:"creditAccountNumber"`
		CreditBankVerificationNumber interface{} `json:"creditBankVerificationNumber"`
		CreditKYCLevel               string      `json:"creditKYCLevel"`
		DebitAccountName             string      `json:"debitAccountName"`
		DebitAccountNumber           string      `json:"debitAccountNumber"`
		DebitBankVerificationNumber  interface{} `json:"debitBankVerificationNumber"`
		DebitKYCLevel                string      `json:"debitKYCLevel"`
		TransactionLocation          string      `json:"transactionLocation"`
		Narration                    string      `json:"narration"`
		Amount                       float64     `json:"amount"` // Amount in NGN (not kobo)
		Fees                         float64     `json:"fees"`
		Vat                          float64     `json:"vat"`
		StampDuty                    float64     `json:"stampDuty"`
		ResponseCode                 string      `json:"responseCode"`
		ResponseMessage              string      `json:"responseMessage"`
		Status                       string      `json:"status"` // "Completed", "Failed", etc.
		IsDeleted                    bool        `json:"isDeleted"`
		CreatedAt                    time.Time   `json:"createdAt"`
		DeclinedAt                   time.Time   `json:"declinedAt"`
		UpdatedAt                    time.Time   `json:"updatedAt"`
		V                            int         `json:"__v"`
	} `json:"data"`
}

// LoadSafeHavenConfig loads necessary configurations from environment variables.
func LoadSafeHavenConfig() error {
	SafeHavenAccessToken = os.Getenv("SAFEHAVEN_ACCESS_TOKEN")
	SafeHavenRefreshToken = os.Getenv("SAFEHAVEN_REFRESH_TOKEN")
	SafeHavenIbsClientID = os.Getenv("SAFEHAVEN_IBS_CLIENT_ID") // Assuming this might be used elsewhere
	SafeHavenClientID = os.Getenv("SAFEHAVEN_CLIENT_ID")
	DebitAccountNumber = os.Getenv("SAFEHAVEN_DEBIT_ACCOUNT_NUMBER") // New env variable for debit account
	SettlementBankCode = os.Getenv("SAFEHAVEN_SETTLEMENT_BANK_CODE")
	SettlementAccountNumber = os.Getenv("SAFEHAVEN_SETTLEMENT_ACCOUNT_NUMBER")
	SafeHavenCallbackURL = os.Getenv("SAFEHAVEN_CALLBACK_URL")

	if SafeHavenAccessToken == "" || SafeHavenClientID == "" || DebitAccountNumber == "" ||
		SettlementBankCode == "" || SettlementAccountNumber == "" || SafeHavenCallbackURL == "" {
		return fmt.Errorf("missing one or more SafeHaven environment variables: SAFEHAVEN_ACCESS_TOKEN, SAFEHAVEN_CLIENT_ID, SAFEHAVEN_DEBIT_ACCOUNT_NUMBER, SAFEHAVEN_SETTLEMENT_BANK_CODE, SAFEHAVEN_SETTLEMENT_ACCOUNT_NUMBER, SAFEHAVEN_CALLBACK_URL")
	}
	return nil
}

// addAuthHeaders adds Authorization and ClientID headers to the request.
func addAuthHeaders(req *http.Request) {
	req.Header.Add("Authorization", "Bearer "+SafeHavenAccessToken)
	req.Header.Add("ClientID", SafeHavenIbsClientID) // Add ClientID from env
}

// makeSafeHavenRequest is a generic function to handle HTTP requests to SafeHaven API.
func makeSafeHavenRequest(method, url string, body interface{}) ([]byte, error) {
	var reqBodyBytes []byte
	if body != nil {
		var err error
		reqBodyBytes, err = json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("error marshalling JSON: %v", err)
		}
	}

	req, err := http.NewRequest(method, url, bytes.NewBuffer(reqBodyBytes))
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	addAuthHeaders(req)
	req.Header.Add("Content-Type", "application/json")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error making request: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		responseBody, _ := ioutil.ReadAll(res.Body)
		return nil, fmt.Errorf("SafeHaven API returned non-success status: %d, message: %s, response: %s", res.StatusCode, res.Status, responseBody)
	}

	return ioutil.ReadAll(res.Body)
}

// FetchSafeHavenServiceCategories fetches service categories for a given service ID.
func FetchSafeHavenServices() ([]byte, error) {
	return makeSafeHavenRequest("GET", GetServicesURLFormat, nil)
}

func FetchSafeHavenServiceCategories(serviceName string) ([]byte, error) {
	var serviceID string

	switch serviceName {
	case "airtime":
		serviceID = AIRTIME_SERVICE_ID
	case "data":
		serviceID = DATA_SERVICE_ID
	case "cable", "cable-tv":
		serviceID = CABLE_SERVICE_ID
	case "utility", "electricity":
		serviceID = UTILITY_SERVICE_ID
	default:
		return nil, fmt.Errorf("unsupported service name: %s", serviceName)
	}

	url := fmt.Sprintf(GetServiceCategoriesURLFormat, serviceID)
	return makeSafeHavenRequest("GET", url, nil)
}

// FetchSafeHavenCategoryProducts fetches products for a given service category ID.
func FetchSafeHavenCategoryProducts(categoryID string) ([]byte, error) {
	url := fmt.Sprintf(GetCategoryProductsURLFormat, categoryID)
	return makeSafeHavenRequest("GET", url, nil)
}

// SafeHavenEntityVerification verifies an entity (e.g., meter number, card number).
func SafeHavenEntityVerification(categoryID, entityNumber string) ([]byte, error) {
	body := SafeHavenVerifyRequestBody{
		CategoryID:   categoryID,
		EntityNumber: entityNumber,
	}
	return makeSafeHavenRequest("POST", VerifyServiceURL, body)
}

// SafeHavenPurchaseService handles the purchase of various service types.
// It uses a polymorphic approach with interface{} for the payload to allow different structs.
func SafeHavenPurchaseService(serviceType string, payload interface{}) ([]byte, error) {
	url := fmt.Sprintf(PurchaseServiceURLFormat, serviceType)

	// Embed common fields into the specific payload before marshaling
	// This part is crucial to ensure DebitAccountNumber and Channel are always present.
	switch p := payload.(type) {
	case *AirtimePurchase:
		p.DebitAccountNumber = DebitAccountNumber
		p.Channel = Channel
	case *DataPurchase:
		p.DebitAccountNumber = DebitAccountNumber
		p.Channel = Channel
	case *CablePurchase:
		p.DebitAccountNumber = DebitAccountNumber
		p.Channel = Channel
	case *UtilityPurchase:
		p.DebitAccountNumber = DebitAccountNumber
		p.Channel = Channel
	default:
		return nil, fmt.Errorf("unsupported purchase payload type: %T", payload)
	}

	return makeSafeHavenRequest("POST", url, payload)
}

// CreateVirtualAccount creates a new virtual account.
// amount is an optional parameter, pass nil if not provided.
func CreateVirtualAccount(externalReference string, optionalAmount *float64) ([]byte, error) {
	reqBody := CreateVirtualAccountRequest{
		ValidFor:    VirtualAccountDefaultValidFor,
		CallbackURL: SafeHavenCallbackURL,
		SettlementAccount: SettlementAccount{
			BankCode:      SettlementBankCode,
			AccountNumber: SettlementAccountNumber,
		},
		AmountControl:     VirtualAccountAmountControl,
		ExternalReference: externalReference,
	}

	if optionalAmount != nil {
		reqBody.Amount = *optionalAmount
	} else {
		reqBody.Amount = VirtualAccountDefaultAmount // Default to 1000 if not provided
	}

	return makeSafeHavenRequest("POST", CreateVirtualAccountURL, reqBody)
}

// DeleteVirtualAccount deletes a virtual account by its ID.
func DeleteVirtualAccount(virtualAccountID string) ([]byte, error) {
	url := fmt.Sprintf(DeleteVirtualAccountURLFormat, virtualAccountID)
	return makeSafeHavenRequest("DELETE", url, nil)
}
