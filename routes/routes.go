package routes

import (
	"app/auth"
	"app/controller" // Import the middleware package
	"app/middleware"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

// Starting route points
var r = mux.NewRouter()

func Routes() {
	// Port for the server
	port := "2020"

	// Public routes that do not require authentication
	public := r.PathPrefix("/v2").Subrouter()

	public.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "Successfully running")
	}).Methods("GET")
	public.HandleFunc("/auth/user/signup", middleware.ValidationMiddleware(auth.RegisterUser, auth.SignUpRequest{})).Methods("POST")
	public.HandleFunc("/auth/user/verifyotp", auth.VerifyOtp).Methods("POST")
	public.HandleFunc("/auth/user/reset-password", middleware.ValidationMiddleware(auth.RequestPasswordReset, auth.ResetMail{})).Methods("POST")
	public.HandleFunc("/auth/user/set-password", middleware.ValidationMiddleware(auth.SetPassword, auth.ResetPasswordBody{})).Methods("POST")
	public.HandleFunc("/auth/user/signin", middleware.ValidationMiddleware(auth.LoginUser, auth.LoginRequest{})).Methods("POST")

	// Protected routes that require authentication
	protected := r.PathPrefix("/v2").Subrouter()
	protected.HandleFunc("/auth/user/transaction-pin", middleware.ValidationMiddleware(auth.CreateTransactionPin, auth.TransactionPinBody{})).Methods("POST")
	protected.HandleFunc("/auth/user/transaction-pin/update", middleware.ValidationMiddleware(auth.UpdateTransactionPin, auth.UpdateTransactionPinBody{})).Methods("POST")
	protected.HandleFunc("/auth/token", controller.Auth).Methods("POST")
	protected.HandleFunc("/user", controller.GetCurrentUser).Methods("GET")
	protected.HandleFunc("/user/transactions", controller.GetTrans).Methods("GET")
	protected.HandleFunc("/user/wallet/transactions", controller.GetWalletTrans).Methods("GET")
	protected.HandleFunc("/user/all", controller.Users).Methods("GET")
	protected.HandleFunc("/auth/user/delete-user", auth.DeleteUser).Methods("POST")
	protected.HandleFunc("/admin/balance", controller.Balance).Methods("GET")

	//Services Routes
	protected.HandleFunc("/services/{service-type}/variations/{service-id}", controller.GetServiceVariations).Methods("GET")
	protected.HandleFunc("/services/{service-type}/verify/{service-id}", middleware.ValidationMiddleware(controller.VerifyService, controller.ServiceRequestBody{})).Methods("POST")
	protected.HandleFunc("/services/{service-type}", controller.GetServices).Methods("GET")
	protected.HandleFunc("/verify-user/{tag}", controller.FetchUserByTag).Methods("GET")

	//Payment routes
	protected.HandleFunc("/payment/banks", controller.FetchBanks).Methods("GET")
	protected.HandleFunc("/payment/verify", middleware.ValidationMiddleware(controller.VerifyAccountDetails, controller.ValidateBankDetailsRequest{})).Methods("POST")
	protected.HandleFunc("/payment/create-recipient", middleware.ValidationMiddleware(controller.CreateRecipient, controller.BankDetailsRequest{})).Methods("POST")
	protected.HandleFunc("/payment/recipients", controller.FetchUserBankDetails).Methods("GET")

	rateLimited := protected.PathPrefix("/").Subrouter()

	// Add sensitive endpoints that need rate limiting
	rateLimited.HandleFunc("/services/{service-type}/purchase/{service-id}",
		middleware.ValidationMiddleware(controller.PurchaseService, controller.PurchaseBodyRequest{})).Methods("POST")
	rateLimited.HandleFunc("/transfer",
		middleware.ValidationMiddleware(controller.TransferToUser, controller.TransferBody{})).Methods("POST")
	// rateLimited.HandleFunc("/payment/withdraw", middleware.ValidationMiddleware(controller.WithdrawMoney, controller.WithdrawMoneyRequest{})).Methods("POST")

	// Apply the middleware to all protected routes
	protected.Use(middleware.AuthMiddleware)
	rateLimited.Use(middleware.RateLimitMiddleware)

	webhook := r.PathPrefix("/webhook").Subrouter()
	webhook.HandleFunc("/paystack", controller.HandlePaystackWebhook)

	// Start the server
	fmt.Println("Running on port " + port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
