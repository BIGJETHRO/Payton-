package routes

import (
	"app/auth"
	"app/controller"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

// Starting route points
var r = mux.NewRouter()

func Routes() {
	//Starting Server and running on port 2020

	port := "2020"

	r.HandleFunc("/health", func (w http.ResponseWriter, r *http.Request) {
	
   io.WriteString(w, string("Successfully running") )

	}).Methods("GET")

	//Endpoints and Route points for users
	r.HandleFunc("/auth/token", controller.Auth).Methods("POST")

	r.HandleFunc("/util/billers", controller.LoadBillers).Methods("GET")
	r.HandleFunc("/util/bill/pay", controller.PayBill).Methods("POST")


	// r.HandleFunc("/db/trans", controller.GetTrans).Methods("GET")

	r.HandleFunc("/user/transactions", controller.Transactions).Methods("GET")
	r.HandleFunc("/user/transactions/approve/{id}", controller.TransApprove).Methods("GET")
	r.HandleFunc("/user/transactions/{id}", controller.GetTrans).Methods("GET")
	r.HandleFunc("/user/wallet/topup/{id}", controller.UpdateWallet).Methods("POST")
	r.HandleFunc("/user/wallet/transactions/{id}", controller.GetWalletTrans).Methods("GET")

	r.HandleFunc("/user/all", controller.Users).Methods("GET")
	r.HandleFunc("/auth/user/signup", auth.RegisterUser).Methods("POST")
	r.HandleFunc("/auth/user/signin", auth.LoginUser).Methods("POST")
	r.HandleFunc("/auth/user/verifyotp", auth.VerifyOtp).Methods("POST")
	r.HandleFunc("/auth/user/reset-password", auth.RequestPasswordReset).Methods("POST")
	r.HandleFunc("/auth/user/set-password", auth.SetPassword).Methods("POST")

	r.HandleFunc("/auth/user/delete-user", auth.DeleteUser).Methods("POST")
	
	r.HandleFunc("/admin/balance", controller.Balance).Methods("GET")

	r.HandleFunc("/services/{service-type}/variations/{service-id}", controller.GetServiceVariations).Methods("GET")
	r.HandleFunc("/services/{service-type}/verify/{service-id}", controller.VerifyService).Methods("POST")
	r.HandleFunc("/services/{service-type}/purchase/{service-id}", controller.PurchaseService).Methods("POST")
	r.HandleFunc("/services/{service-type}", controller.GetServices).Methods("GET")
	
	fmt.Println("running on port " + port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
