package routes

import (
	"app/controller"       // Main controller
	"app/controller/admin" // Admin controller
	"app/controller/auth"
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
	protected.HandleFunc("/user/wallet/transactions", controller.GetWalletTrans).Methods("GET")
	protected.HandleFunc("/user/all", controller.Users).Methods("GET") // Note: This likely needs pagination/filtering too. Consider replacing with /admin/users.
	protected.HandleFunc("/auth/user/delete-user", auth.DeleteUser).Methods("POST")
	// The original Balance was here, moving it to admin
	protected.HandleFunc("/verify-user/{tag}", controller.FetchUserByTag).Methods("GET")

	// SafeHaven Specific Routes
	protected.HandleFunc("/safehaven/services/{service-id}/categories", controller.SafeHavenGetServiceCategories).Methods("GET")
	protected.HandleFunc("/safehaven/categories/{category-id}/products", controller.SafeHavenGetCategoryProducts).Methods("GET")
	protected.HandleFunc("/safehaven/verify/{service-type}/{category-id}", middleware.ValidationMiddleware(controller.SafeHavenVerifyService, controller.ServiceRequestBody{})).Methods("POST")

	// SafeHaven Virtual Account Routes
	protected.HandleFunc("/safehaven/virtual-accounts", middleware.ValidationMiddleware(controller.SafeHavenCreateVirtualAccount, controller.CreateVirtualAccountRequestBody{})).Methods("POST")
	protected.HandleFunc("/safehaven/virtual-accounts/{id}", controller.SafeHavenDeleteVirtualAccount).Methods("DELETE")
	protected.HandleFunc("/safehaven/virtual-accounts/funding-requests", controller.SafeHavenGetUserFundingRequests).Methods("GET") // User-specific funding requests

	// --- Admin Routes ---
	adminRouter := r.PathPrefix("/v2/admin").Subrouter()
	// You might want an additional middleware here to check for 'admin' role

	adminRouter.HandleFunc("/users", admin.FetchAllUsers).Methods("GET")
	adminRouter.HandleFunc("/users/{id}", admin.FetchUser).Methods("GET") // New endpoint to fetch single user
	adminRouter.HandleFunc("/transactions", admin.FetchAllTransactions).Methods("GET")
	adminRouter.HandleFunc("/transactions/{id}", admin.FetchTransaction).Methods("GET")
	adminRouter.HandleFunc("/funding-requests", admin.FetchAllFundingRequests).Methods("GET")
	adminRouter.HandleFunc("/users/{id}/restrict", middleware.ValidationMiddleware(admin.RestrictUser, admin.RestrictUserBodyRequest{})).Methods("POST")
	adminRouter.HandleFunc("/users/{id}/transactions/paginated", admin.GetTransactionsForUserPaginatedHandler).Methods("GET")

	// NEW: Admin Authentication Routes
	adminAuthRouter := r.PathPrefix("/v2/admin/auth").Subrouter()
	adminAuthRouter.HandleFunc("/signup", middleware.ValidationMiddleware(admin.RegisterAdmin, admin.AdminSignUpRequest{})).Methods("POST")
	adminAuthRouter.HandleFunc("/verifyotp", admin.VerifyAdminOtp).Methods("POST") // OTP via Headers
	adminAuthRouter.HandleFunc("/reset-password-request", middleware.ValidationMiddleware(admin.RequestAdminPasswordReset, admin.AdminResetMail{})).Methods("POST")
	adminAuthRouter.HandleFunc("/reset-password", middleware.ValidationMiddleware(admin.SetAdminPassword, admin.AdminResetPasswordBody{})).Methods("POST")
	adminAuthRouter.HandleFunc("/signin", middleware.ValidationMiddleware(admin.LoginAdmin, admin.AdminLoginRequest{})).Methods("POST")

	// // Fetch transactions of one particular user (paginated)
	// protected.HandleFunc("/user/{id}/transactions/paginated", controller.GetTransactionsForUserPaginatedHandler).Methods("GET")

	rateLimited := protected.PathPrefix("/").Subrouter()

	// Add sensitive endpoints that need rate limiting
	rateLimited.HandleFunc("/services/{service-type}/purchase/{service-id}",
		middleware.ValidationMiddleware(controller.PurchaseService, controller.PurchaseBodyRequest{})).Methods("POST")
	rateLimited.HandleFunc("/safehaven/purchase/{service-type}", middleware.ValidationMiddleware(controller.SafeHavenPurchaseService, controller.SafeHavenPurchaseBodyRequest{})).Methods("POST")
	rateLimited.HandleFunc("/funding", middleware.ValidationMiddleware(controller.GenerateTransactionRequestId, controller.CreateTransactionIdRequestBody{})).Methods("POST")

	// Apply the middleware to all protected routes (excluding the new adminRouter which has its own)

	adminRouter.Use(middleware.AdminAuthMiddleware) // All admin routes should be protected
	protected.Use(middleware.AuthMiddleware)
	rateLimited.Use(middleware.RateLimitMiddleware)

	// Webhooks
	webhook := r.PathPrefix("/webhook").Subrouter()
	webhook.HandleFunc("/paystack", controller.HandlePaystackWebhook)
	webhook.HandleFunc("/safehaven", controller.HandleSafeHavenWebhook).Methods("POST")

	// rateLimited.HandleFunc("/transfer",
	// 	middleware.ValidationMiddleware(controller.TransferToUser, controller.TransferBody{})).Methods("POST")

	// adminRouter.HandleFunc("/balance", controller.Balance).Methods("GET") // Moved balance here

	// Services Routes (for external APIs or generic)
	// protected.HandleFunc("/services/{service-type}/variations/{service-id}", controller.GetServiceVariations).Methods("GET")
	// protected.HandleFunc("/services/{service-type}/verify/{service-id}", middleware.ValidationMiddleware(controller.VerifyService, controller.ServiceRequestBody{})).Methods("POST")
	// protected.HandleFunc("/services/{service-type}", controller.GetServices).Methods("GET")

	//Payment routes
	// protected.HandleFunc("/payment/banks", controller.FetchBanks).Methods("GET")
	// protected.HandleFunc("/payment/verify", middleware.ValidationMiddleware(controller.VerifyAccountDetails, controller.ValidateBankDetailsRequest{})).Methods("POST")
	// protected.HandleFunc("/payment/create-recipient", middleware.ValidationMiddleware(controller.CreateRecipient, controller.BankDetailsRequest{})).Methods("POST")
	// protected.HandleFunc("/payment/recipients", controller.FetchUserBankDetails).Methods("GET")

	// Start the server
	fmt.Println("Running on port " + port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
