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
	public := r.PathPrefix("/").Subrouter()
	public.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "Successfully running")
	}).Methods("GET")
	public.HandleFunc("/auth/user/signup", auth.RegisterUser).Methods("POST")
	public.HandleFunc("/auth/user/signin", auth.LoginUser).Methods("POST")
	public.HandleFunc("/auth/user/verifyotp", auth.VerifyOtp).Methods("POST")
	public.HandleFunc("/auth/user/reset-password", auth.RequestPasswordReset).Methods("POST")
	public.HandleFunc("/auth/user/set-password", auth.SetPassword).Methods("POST")

	// Protected routes that require authentication
	protected := r.PathPrefix("/").Subrouter()
	protected.HandleFunc("/auth/user/transaction-pin", auth.CreateTransactionPin).Methods("POST")
	protected.HandleFunc("/auth/user/transaction-pin/update", auth.UpdateTransactionPin).Methods("POST")
	protected.HandleFunc("/auth/token", controller.Auth).Methods("POST")
	protected.HandleFunc("/user", controller.GetCurrentUser).Methods("GET")
	protected.HandleFunc("/util/billers", controller.LoadBillers).Methods("GET")
	protected.HandleFunc("/util/bill/pay", controller.PayBill).Methods("POST")
	protected.HandleFunc("/user/transactions/approve", controller.TransApprove).Methods("GET")
	protected.HandleFunc("/user/transactions", controller.GetTrans).Methods("GET")
	protected.HandleFunc("/user/wallet/topup", controller.UpdateWallet).Methods("POST")
	protected.HandleFunc("/user/wallet/transactions", controller.GetWalletTrans).Methods("GET")
	protected.HandleFunc("/user/all", controller.Users).Methods("GET")
	protected.HandleFunc("/auth/user/delete-user", auth.DeleteUser).Methods("POST")
	protected.HandleFunc("/admin/balance", controller.Balance).Methods("GET")
	protected.HandleFunc("/services/{service-type}/variations/{service-id}", controller.GetServiceVariations).Methods("GET")
	protected.HandleFunc("/services/{service-type}/verify/{service-id}", controller.VerifyService).Methods("POST")
	protected.HandleFunc("/services/{service-type}/purchase/{service-id}", controller.PurchaseService).Methods("POST")
	protected.HandleFunc("/services/{service-type}", controller.GetServices).Methods("GET")
	protected.HandleFunc("/transfer", controller.TransferToUser).Methods("POST")
	protected.HandleFunc("/verify-user/{tag}", controller.FetchUserByTag).Methods("GET")

	// Apply the middleware to all protected routes
	protected.Use(middleware.AuthMiddleware)

	// Start the server
	fmt.Println("Running on port " + port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
