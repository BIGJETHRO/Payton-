package admin

import (
	"app/db"
	"app/models" // For models.Balance(), assuming it's here

	// Assuming this contains StructureErrorResponse and StructureResponse
	structs "app/struct"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux" // Assuming mux is used for routing and params
)

// PaginationResponse struct for consistent API responses with pagination metadata
type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	TotalCount int         `json:"total_count"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	TotalPages int         `json:"total_pages"`
	Message    string      `json:"message"`
	Status     string      `json:"status"`
}

// Balance (Moved from main controller.go)
func Balance(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json") // Ensure Content-Type is set first
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	// Assuming models.Balance() exists and returns []byte, error for general balance
	// If it's a specific admin balance, ensure proper access control.
	// For now, retaining original functionality but considering it an admin function.
	resp, err := models.Balance()
	if err != nil {
		log.Printf("ERROR: Failed to fetch balance: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse(fmt.Sprintf("Failed to fetch balance: %v", err)))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(resp) // Assuming resp is already JSON
}

// FetchAllUsers fetches all users with pagination and optional filters.
func FetchAllUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	log.Println("Admin: Fetching all users...")

	// Parse pagination parameters with new defaults
	pageStr := r.URL.Query().Get("page")
	pageSizeStr := r.URL.Query().Get("page_size")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1 // Default to page 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 {
		pageSize = 30 // Default to 30 items per page
	}

	// Parse optional filters - all are now optional
	searchFilter := r.URL.Query().Get("search") // Single search parameter
	nameFilter := searchFilter                  // Use search for name filtering
	emailFilter := searchFilter                 // Use search for email filtering
	idFilter := r.URL.Query().Get("id")         // Keep ID filter separate and optional

	users, totalCount, err := db.GetUsersPaginated(page, pageSize, nameFilter, emailFilter, idFilter)
	if err != nil {
		log.Printf("ERROR: Failed to fetch paginated users: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse(fmt.Sprintf("Failed to fetch users: %v", err)))
		return
	}

	totalPages := (totalCount + pageSize - 1) / pageSize

	response := PaginatedResponse{
		Data:       users,
		TotalCount: totalCount,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
		Message:    "Users fetched successfully",
		Status:     "success",
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
	log.Printf("Admin: Fetched %d users (page %d/%d)", len(users), page, totalPages)
}

// FetchUser fetches a single user by their ID.
func FetchUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	log.Println("Admin: Fetching single user...")

	params := mux.Vars(r)
	userIDStr := params["id"]
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid user ID format"))
		return
	}

	user, err := db.GetUserbyId(userID) // Reusing existing db function
	if err != nil {
		log.Printf("ERROR: Failed to fetch user %d: %v", userID, err)
		w.WriteHeader(http.StatusNotFound) // Or InternalServerError based on error type
		json.NewEncoder(w).Encode(structs.StructureErrorResponse(fmt.Sprintf("Failed to fetch user: %v", err)))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(user, fmt.Sprintf("User %d fetched successfully", userID)))
	log.Printf("Admin: Fetched user %d", userID)
}

func FetchTransaction(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	log.Println("Admin: Fetching single transaction...")

	params := mux.Vars(r)
	transactionIDStr := params["id"]
	transactionID, err := strconv.Atoi(transactionIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid transaction ID format"))
		return
	}

	transaction, err := db.GetTransactionById(transactionID)
	if err != nil {
		log.Printf("ERROR: Failed to fetch transaction %d: %v", transactionID, err)
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse(fmt.Sprintf("Failed to fetch transaction: %v", err)))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(transaction, fmt.Sprintf("Transaction %d fetched successfully", transactionID)))
	log.Printf("Admin: Fetched transaction %d", transactionID)
}

func FetchAllTransactions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	log.Println("Admin: Fetching all transactions...")

	// Parse pagination parameters
	pageStr := r.URL.Query().Get("page")
	pageSizeStr := r.URL.Query().Get("page_size")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}
	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 {
		pageSize = 10
	}

	// Parse optional filters
	typeFilter := r.URL.Query().Get("type") // Service type like "AIRTIME", "Funding"
	statusFilter := r.URL.Query().Get("status")
	userIDFilter := r.URL.Query().Get("user_id")

	transactions, totalCount, err := db.GetAllTransactionsPaginated(page, pageSize, typeFilter, statusFilter, userIDFilter)
	if err != nil {
		log.Printf("ERROR: Failed to fetch paginated transactions: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse(fmt.Sprintf("Failed to fetch transactions: %v", err)))
		return
	}

	totalPages := (totalCount + pageSize - 1) / pageSize

	response := PaginatedResponse{
		Data:       transactions,
		TotalCount: totalCount,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
		Message:    "Transactions fetched successfully",
		Status:     "success",
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
	log.Printf("Admin: Fetched %d transactions (page %d/%d)", len(transactions), page, totalPages)
}

// FetchAllFundingRequests fetches all funding requests with pagination and optional filters.
func FetchAllFundingRequests(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	log.Println("Admin: Fetching all funding requests...")

	// Parse pagination parameters
	pageStr := r.URL.Query().Get("page")
	pageSizeStr := r.URL.Query().Get("page_size")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}
	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 {
		pageSize = 10
	}

	// Parse optional filters
	statusFilter := r.URL.Query().Get("status")
	userIDFilter := r.URL.Query().Get("user_id")

	fundingRequests, totalCount, err := db.GetAllFundingRequestsPaginated(page, pageSize, statusFilter, userIDFilter)
	if err != nil {
		log.Printf("ERROR: Failed to fetch paginated funding requests: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse(fmt.Sprintf("Failed to fetch funding requests: %v", err)))
		return
	}

	totalPages := (totalCount + pageSize - 1) / pageSize

	response := PaginatedResponse{
		Data:       fundingRequests,
		TotalCount: totalCount,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
		Message:    "Funding requests fetched successfully",
		Status:     "success",
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
	log.Printf("Admin: Fetched %d funding requests (page %d/%d)", len(fundingRequests), page, totalPages)
}

// RestrictUserBodyRequest defines the request body for restricting/unrestricting a user.
type RestrictUserBodyRequest struct {
	Action string `json:"action" validate:"required,oneof=lock unlock"` // "lock" or "unlock"
}

// RestrictUser handles locking or unlocking a user account.
func RestrictUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	log.Println("Admin: Restricting user access...")

	params := mux.Vars(r)
	userIDStr := params["id"]
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid user ID format"))
		return
	}

	var reqBody RestrictUserBodyRequest
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid request body"))
		return
	}
	defer r.Body.Close()

	var message string
	if reqBody.Action == "lock" {
		err = db.LockUser(userID)
		message = "User locked successfully"
	} else if reqBody.Action == "unlock" {
		err = db.UnlockUser(userID)
		message = "User unlocked successfully"
	} else {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse("Invalid action. Must be 'lock' or 'unlock'"))
		return
	}

	if err != nil {
		log.Printf("ERROR: Failed to perform action '%s' for user %d: %v", reqBody.Action, userID, err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse(fmt.Sprintf("Failed to %s user: %v", reqBody.Action, err)))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(structs.StructureResponse(nil, message))
	log.Printf("Admin: User %d %sed successfully.", userID, reqBody.Action)
}

func GetTransactionsForUserPaginatedHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	log.Println("Fetching user-specific paginated transactions...")

	params := mux.Vars(r)
	userID := params["id"] // The ID of the user whose transactions are to be fetched

	// Parse pagination parameters
	pageStr := r.URL.Query().Get("page")
	pageSizeStr := r.URL.Query().Get("page_size")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}
	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 {
		pageSize = 10
	}

	transactions, totalCount, err := db.GetTransactionsForUserPaginated(userID, page, pageSize)
	if err != nil {
		log.Printf("ERROR: Failed to fetch paginated transactions for user %s: %v", userID, err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(structs.StructureErrorResponse(fmt.Sprintf("Failed to fetch user transactions: %v", err)))
		return
	}

	totalPages := (totalCount + pageSize - 1) / pageSize

	response := PaginatedResponse{ // Ensure PaginatedResponse is accessible here, e.g., in app/structs
		Data:       transactions,
		TotalCount: totalCount,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
		Message:    fmt.Sprintf("Transactions for user %s fetched successfully", userID),
		Status:     "success",
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
	log.Printf("Fetched %d transactions for user %s (page %d/%d)", len(transactions), userID, page, totalPages)
}
