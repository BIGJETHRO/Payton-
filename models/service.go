package models

import (
	"encoding/base64"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"net/url"
	"os"
)

var (
	FetchServiceUrl    string
	FetchVariationsUrl string
	VerifyServiceUrl   string
	PurchaseServiceUrl string
	TestApiKey         string
	TestPublicKey      string
	TestSecretKey      string
	Username           string
	Password           string
	API                string
	Public             string
	Secret             string
	PaystackSecretKey  string
	Environment        string
	FirebaseAuth       string
)

func LoadConfig() error {
	Environment = os.Getenv("GO_ENV")

	if Environment == "development" {
		PaystackSecretKey = os.Getenv("PAYSTACK_TEST_SECRET")
	} else {
		PaystackSecretKey = os.Getenv("PAYSTACK_LIVE_SECRET")
	}

	// Load all other environment variables
	FetchServiceUrl = os.Getenv("FETCH_SERVICE_URL")
	FetchVariationsUrl = os.Getenv("FETCH_VARIATIONS_URL")
	VerifyServiceUrl = os.Getenv("VERIFY_SERVICE_URL")
	PurchaseServiceUrl = os.Getenv("PURCHASE_SERVICE_URL")
	TestApiKey = os.Getenv("VTU_TEST_API")
	TestPublicKey = os.Getenv("VTU_TEST_PUBLIC_KEY")
	TestSecretKey = os.Getenv("VTU_TEST_SECRET_KEY")
	Username = os.Getenv("VTU_USER")
	Password = os.Getenv("VTU_PASSWORD")
	API = os.Getenv("VTU_APIV1")
	Public = os.Getenv("VTU_PUBLIC")
	Secret = os.Getenv("VTU_SECRET")
	FirebaseAuth = os.Getenv("FIREBASE_AUTH")

	// Validate critical environment variables
	requiredEnvVars := map[string]string{
		"FETCH_SERVICE_URL":    FetchServiceUrl,
		"FETCH_VARIATIONS_URL": FetchVariationsUrl,
		"VERIFY_SERVICE_URL":   VerifyServiceUrl,
		"PURCHASE_SERVICE_URL": PurchaseServiceUrl,
		"PASYSTACK_KEY":        PaystackSecretKey,
	}

	if Environment == "development" {
		requiredEnvVars["USERNAME"] = Username
		requiredEnvVars["PASSWORD"] = Password
	} else {
		requiredEnvVars["VTU_APIV1"] = API
		requiredEnvVars["VTU_PUBLIC"] = Public
		requiredEnvVars["VTU_SECRET"] = Secret
	}

	for key, value := range requiredEnvVars {
		if value == "" {
			return fmt.Errorf("environment variable %s is not set", key)
		}
	}

	return nil
}

func Auther() string {
	auth := Username + ":" + Password
	return base64.StdEncoding.EncodeToString([]byte(auth))
}

// addHeaders adds the appropriate headers based on environment and request method
func addHeaders(req *http.Request, isPost bool) {
	if Environment == "development" {
		if isPost {
			req.Header.Add("api-key", TestApiKey)
			req.Header.Add("secret-key", TestSecretKey)
		} else {
			req.Header.Add("Authorization", "Basic "+Auther())
		}

	} else {
		req.Header.Add("api-key", API)
		if isPost {
			req.Header.Add("secret-key", Secret)
		} else {
			req.Header.Add("public-key", Public)
		}
	}
}

func Services(serviceType string) ([]byte, error) {
	u, err := url.Parse(FetchServiceUrl)
	if err != nil {
		return nil, fmt.Errorf("error parsing URL: %v", err)
	}

	params := url.Values{}
	params.Add("identifier", serviceType)
	u.RawQuery = params.Encode()

	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	addHeaders(req, false)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	return ioutil.ReadAll(res.Body)
}

func ServiceId(serviceId string) ([]byte, error) {
	u, err := url.Parse(FetchVariationsUrl)
	if err != nil {
		return nil, fmt.Errorf("error parsing URL: %v", err)
	}

	params := url.Values{}
	params.Add("serviceID", serviceId)
	u.RawQuery = params.Encode()

	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	addHeaders(req, false)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	return ioutil.ReadAll(res.Body)
}

func VerifyService(serviceId, billersCode, serviceType string, meterType *string) ([]byte, error) {
	log.Printf("INFO: Starting service verification - ServiceID: %s, BillersCode: %s", serviceId, billersCode)

	u, err := url.Parse(VerifyServiceUrl)
	if err != nil {
		log.Printf("ERROR: Failed to parse verification URL: %v", err)
		return nil, fmt.Errorf("error parsing URL: %v", err)
	}

	params := url.Values{}
	params.Add("serviceID", serviceId)
	params.Add("billersCode", billersCode)
	if meterType != nil {
		params.Add("type", *meterType)
		log.Printf("INFO: Including meter type in verification: %s", *meterType)
	}
	u.RawQuery = params.Encode()

	log.Printf("INFO: Making verification request to: %s", u.String())

	req, err := http.NewRequest("POST", u.String(), nil)
	if err != nil {
		log.Printf("ERROR: Failed to create verification request: %v", err)
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	addHeaders(req, true)
	log.Printf("INFO: Added headers to verification request")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("ERROR: Failed to execute verification request: %v", err)
		return nil, err
	}
	defer res.Body.Close()

	log.Printf("INFO: Verification request completed with status: %d", res.StatusCode)

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		log.Printf("ERROR: Failed to read verification response body: %v", err)
		return nil, fmt.Errorf("error reading response body: %v", err)
	}

	log.Printf("INFO: Successfully completed service verification for ServiceID: %s", serviceId)
	return body, nil
}

func PurchaseService(serviceId, amount, requestId, phone string, billersCode, variationCode, subscriptionType, quantity *string) ([]byte, error) {
	log.Printf("INFO: Starting service purchase - ServiceID: %s, RequestID: %s, Amount: %s",
		serviceId, requestId, amount)

	u, err := url.Parse(PurchaseServiceUrl)
	if err != nil {
		log.Printf("ERROR: Failed to parse purchase URL: %v", err)
		return nil, fmt.Errorf("error parsing URL: %v", err)
	}

	params := url.Values{}
	params.Add("request_id", requestId)
	params.Add("serviceID", serviceId)
	params.Add("amount", amount)
	params.Add("phone", phone)

	// Log optional parameters
	if subscriptionType != nil {
		params.Add("subscription_type", *subscriptionType)
		log.Printf("INFO: Including subscription type: %s", *subscriptionType)
	}
	if billersCode != nil {
		params.Add("billersCode", *billersCode)
		log.Printf("INFO: Including billers code: %s", *billersCode)
	}
	if quantity != nil {
		params.Add("quantity", *quantity)
		log.Printf("INFO: Including quantity: %s", *quantity)
	}
	if variationCode != nil {
		params.Add("variation_code", *variationCode)
		log.Printf("INFO: Including variation code: %s", *variationCode)
	}

	u.RawQuery = params.Encode()
	log.Printf("INFO: Making purchase request to: %s", u.String())

	req, err := http.NewRequest("POST", u.String(), nil)
	if err != nil {
		log.Printf("ERROR: Failed to create purchase request: %v", err)
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	addHeaders(req, true)
	log.Printf("INFO: Added headers to purchase request")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("ERROR: Failed to execute purchase request: %v", err)
		return nil, err
	}
	defer res.Body.Close()

	log.Printf("INFO: Purchase request completed with status: %d", res.StatusCode)

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		log.Printf("ERROR: Failed to read purchase response body: %v", err)
		return nil, fmt.Errorf("error reading response body: %v", err)
	}

	log.Printf("INFO: Successfully completed service purchase for RequestID: %s", requestId)
	return body, nil
}
