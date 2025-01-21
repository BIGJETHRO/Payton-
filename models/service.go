package models

import (
	"encoding/base64"
	"fmt"
	"io/ioutil"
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
)

func LoadConfig() error {

	serverEnv := os.Getenv("GO_ENV")

	// Select DSN based on environment

	if serverEnv == "development" {
		PaystackSecretKey = os.Getenv("PAYSTACK_TEST_SECRET")
	} else {
		PaystackSecretKey = os.Getenv("PAYSTACK_LIVE_SECRET")
	}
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

	// Validate critical environment variables
	requiredEnvVars := map[string]string{
		"FETCH_SERVICE_URL":    FetchServiceUrl,
		"FETCH_VARIATIONS_URL": FetchVariationsUrl,
		"VERIFY_SERVICE_URL":   VerifyServiceUrl,
		"PURCHASE_SERVICE_URL": PurchaseServiceUrl,
		"USERNAME":             Username,
		"PASSWORD":             Password,
		"PASYSTACK_KEY":        PaystackSecretKey,
	}

	fmt.Println(PaystackSecretKey)
	for key, value := range requiredEnvVars {
		if value == "" {
			return fmt.Errorf("environment variable %s is not set", key)
		}
	}

	return nil
}

func Auther() string {
	auth := Username + ":" + Password
	// Base64 encode the auth string
	encodedAuth := base64.StdEncoding.EncodeToString([]byte(auth))
	return encodedAuth
}

func Services(serviceType string) ([]byte, error) {

	u, err := url.Parse(FetchServiceUrl)
	if err != nil {
		fmt.Println("Error parsing URL:", err)
		return nil, err
	}

	params := url.Values{}
	params.Add("identifier", serviceType)

	u.RawQuery = params.Encode()

	req, _ := http.NewRequest("GET", u.String(), nil)

	req.Header.Add("Authorization", "Basic "+Auther())
	req.Header.Add("api-key", API)
	req.Header.Add("public-key", Public)
	req.Header.Add("secret-key", Secret)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	return body, nil

}

func ServiceId(serviceId string) ([]byte, error) {

	u, err := url.Parse(FetchVariationsUrl)
	if err != nil {
		fmt.Println("Error parsing URL:", err)
		return nil, err
	}

	params := url.Values{}
	params.Add("serviceID", serviceId)

	u.RawQuery = params.Encode()

	req, _ := http.NewRequest("GET", u.String(), nil)

	req.Header.Add("Authorization", "Basic "+Auther())

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	return body, nil

}

func VerifyService(serviceId, billersCode, serviceType string, meterType *string) ([]byte, error) {

	u, err := url.Parse(VerifyServiceUrl)
	if err != nil {
		fmt.Println("Error parsing URL:", err)
		return nil, err
	}

	params := url.Values{}
	params.Add("serviceID", serviceId)
	params.Add("billersCode", billersCode)

	// Add optional meterType parameter if provided
	if meterType != nil {

		params.Add("type", *meterType)
	}

	u.RawQuery = params.Encode()

	req, _ := http.NewRequest("POST", u.String(), nil)

	// req.Header.Add("Authorization", "Basic "+Auther())
	req.Header.Add("api-key", TestApiKey)
	req.Header.Add("public-key", TestPublicKey)
	req.Header.Add("secret-key", TestSecretKey)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	return body, nil

}

func PurchaseService(serviceId, amount, requestId, phone string, billersCode, variationCode, subscriptionType, quantity *string) ([]byte, error) {

	u, err := url.Parse(PurchaseServiceUrl)
	if err != nil {
		fmt.Println("Error parsing URL:", err)
		return nil, err
	}
	params := url.Values{}
	params.Add("request_id", requestId)
	params.Add("serviceID", serviceId)

	params.Add("amount", amount)
	params.Add("phone", phone)

	// Add optional paymentType parameter if provided
	if subscriptionType != nil {
		params.Add("subscription_type", *subscriptionType)
	}

	if billersCode != nil {
		params.Add("billersCode", *billersCode)
	}
	if quantity != nil {
		params.Add("quantity", *quantity)
	}

	// Add optional paymentType parameter if provided
	if variationCode != nil {
		params.Add("variation_code", *variationCode)
	}

	u.RawQuery = params.Encode()
	// Log the full URL with parameters
	fmt.Println("Full Request URL:", u.String())

	req, _ := http.NewRequest("POST", u.String(), nil)

	//req.Header.Add("Authorization", "Basic "+Auther())
	req.Header.Add("api-key", TestApiKey)
	req.Header.Add("public-key", TestPublicKey)
	req.Header.Add("secret-key", TestSecretKey)

	res, err := http.DefaultClient.Do(req)
	if err != nil {

		return nil, err
	}

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {

		return nil, err
	}

	return body, nil

}
