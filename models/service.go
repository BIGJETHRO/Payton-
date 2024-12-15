package models

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
)


var (
	fetchServiceUrl = "https://vtpass.com/api/services"
	fetchVariationsUrl = "https://vtpass.com/api/service-variations"
	verifyServiceUrl = "https://sandbox.vtpass.com/api/merchant-verify"
	purchaseServiceUrl = "https://sandbox.vtpass.com/api/pay"
	testApiKey = "6106a6abec1114cc73e59c24b634d6c4"
	testPublicKey = "PK_946d7a46e971ddc7dac61bc3254cab5acae6d2fda2f"
	testSecretKey = "SK_4867c458bdb1d89f3d3794b0643111f563f135cbae6"
)



func Services(serviceType string) ([]byte, error) {

	u, err := url.Parse(fetchServiceUrl)
	if err != nil {
fmt.Println("Error parsing URL:", err )
return nil, err
}

params := url.Values{}
params.Add("identifier", serviceType)

u.RawQuery = params.Encode()

req, _ := http.NewRequest("GET", u.String(), nil)

req.Header.Add("Authorization", "Basic "+Auther())
req.Header.Add("api-key", api)
	req.Header.Add("public-key", public)
	req.Header.Add("secret-key", secret)


	res, err := http.DefaultClient.Do(req)
	if err!= nil {
        return nil, err
    }

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	return body, nil

}



func ServiceId(serviceId string) ([]byte, error) {
	print(serviceId)

	u, err := url.Parse(fetchVariationsUrl)
	if err != nil {
fmt.Println("Error parsing URL:", err )
return nil, err
}

params := url.Values{}
params.Add("serviceID", serviceId)

u.RawQuery = params.Encode()

req, _ := http.NewRequest("GET", u.String(), nil)

req.Header.Add("Authorization", "Basic "+Auther())



	res, err := http.DefaultClient.Do(req)
	if err!= nil {
        return nil, err
    }

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	return body, nil

}


func VerifyService(serviceId, billersCode, serviceType string, meterType *string) ([]byte, error){

u, err := url.Parse(verifyServiceUrl)
if err != nil {
	fmt.Println("Error parsing URL:", err )
    return nil, err
}
print(billersCode)
params := url.Values{}
params.Add("serviceID", serviceId)
params.Add("billersCode", billersCode)

// Add optional meterType parameter if provided
if meterType != nil {
	print("I go into meterType")
	params.Add("type", *meterType)
}


u.RawQuery = params.Encode()

req, _ := http.NewRequest("POST", u.String(), nil)

//req.Header.Add("Authorization", "Basic "+Auther())
req.Header.Add("api-key", testApiKey)
req.Header.Add("public-key", testPublicKey)
req.Header.Add("secret-key", testSecretKey)


res, err := http.DefaultClient.Do(req)
if err!= nil {
    return nil, err
}

body, err := ioutil.ReadAll(res.Body)
if err!= nil {
    return nil, err
}

return body, nil

}


func PurchaseService(serviceId, amount, requestId, phone string,  billersCode, variationCode, subscriptionType, quantity *string) ([]byte, error){

	u, err := url.Parse(purchaseServiceUrl)
	if err != nil {
		fmt.Println("Error parsing URL:", err )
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
	
	req, _ := http.NewRequest("POST", u.String(), nil)
	
	//req.Header.Add("Authorization", "Basic "+Auther())
	req.Header.Add("api-key", testApiKey)
	req.Header.Add("public-key", testPublicKey)
	req.Header.Add("secret-key", testSecretKey)
	
	
	res, err := http.DefaultClient.Do(req)
	if err!= nil {
	
		return nil, err
	}
	
	body, err := ioutil.ReadAll(res.Body)
	if err!= nil {
		
		return nil, err
	}
	
	return body, nil
	
	}