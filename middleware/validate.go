package middleware

import (
	structs "app/struct"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func init() {
	validate = validator.New()
}

func ValidationMiddleware(next http.HandlerFunc, requestType interface{}) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Validation middleware called")
		w.Header().Set("Content-Type", "application/json")

		if r.Method == "GET" {
			next.ServeHTTP(w, r)
			return
		}

		// Read the body
		bodyBytes, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(structs.StructureErrorResponse("Error reading request body"))
			return
		}
		defer r.Body.Close()

		// Restore the body for the first validation
		r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

		val := reflect.New(reflect.TypeOf(requestType)).Interface()

		if err := json.NewDecoder(r.Body).Decode(val); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid request format"))
			return
		}

		if err := validate.Struct(val); err != nil {
			var errorMessages string

			switch err.(type) {
			case validator.ValidationErrors:
				validationErrors := err.(validator.ValidationErrors)
				errorMessages = formatValidationErrors(validationErrors)
			case *validator.InvalidValidationError:
				errorMessages = "Invalid validation error: " + err.Error()
			default:
				errorMessages = "Validation error: " + err.Error()
			}

			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(structs.StructureErrorResponse(errorMessages))
			return
		}

		// Restore the body again for the next handler
		r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

		ctx := context.WithValue(r.Context(), "validatedRequest", val)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

func formatValidationErrors(errors validator.ValidationErrors) string {
	var errorMessages []string
	for _, err := range errors {
		switch err.Field() {
		case "AccountNumber":
			errorMessages = append(errorMessages, "account number must be exactly 10 digits")
		case "AccountName":
			errorMessages = append(errorMessages, "account name must be between 2 and 100 characters")
		case "BankCode":
			errorMessages = append(errorMessages, "invalid bank code")
		case "TransactionPin":
			errorMessages = append(errorMessages, "transaction PIN must be exactly 4 digits")
		case "Amount":
			errorMessages = append(errorMessages, "amount must be between 1 and 10,000,000")
		case "RecipientId":
			errorMessages = append(errorMessages, "recipient ID is required")
		case "Email":
			errorMessages = append(errorMessages, "please provide a valid email address")
		case "Password":
			errorMessages = append(errorMessages, "password must be at least 6 characters long")
		case "Phone":
			errorMessages = append(errorMessages, "please provide a valid phone number")
		case "Fullname":
			errorMessages = append(errorMessages, "full name must be between 2 and 100 characters")
		default:
			// Include the actual validation tag and param in the error message
			msg := fmt.Sprintf("%s field failed validation: %s", err.Field(), err.Tag())
			if err.Param() != "" {
				msg += fmt.Sprintf(" (parameter: %s)", err.Param())
			}
			errorMessages = append(errorMessages, msg)
		}
	}
	return strings.Join(errorMessages, "; ")
}
