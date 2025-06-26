package db

import (
	structs "app/struct"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	_ "github.com/lib/pq"
)

// Struct definitions remain the same
type User struct {
	ID     int
	FName  string
	LName  string
	Email  string
	Wallet string
}

type User2 struct {
	ID             int     `json:"id"`
	Fullname       string  `json:"fullname"`
	Phone          string  `json:"phone"`
	Wallet         float64 `json:"wallet"`
	Email          string  `json:"email"`
	Verified       bool    `json:"verified_email"`
	Password       string  `json:"-"`
	TransactionPin string  `json:"transaction_pin"`
	PinSet         bool    `json:"-"`
	UserTag        string  `json:"user_tag"`
	BankSet        bool    `json:"bank_set"`
	Locked         bool    `json:"locked"`
	DeviceId       *string `json:"device_id"`
}

type Transaction struct {
	IconUrl       string  `json:"icon_url"`
	Title         string  `json:"title"`
	Date          string  `json:"date"`
	Time          string  `json:"time"`
	Amount        string  `json:"amount"`
	Status        string  `json:"status"`
	User          string  `json:"user"`
	Service       string  `json:"service"`
	TransactionId string  `json:"token"`
	Recipient     string  `json:"recipient"`
	PurchaseToken *string `json:"purchase_token"`
	ID            int     `json:"id"`
}

type TransactionPayload struct {
	IconUrl       string  `json:"icon_url"`
	Title         string  `json:"title"`
	Date          string  `json:"date"`
	Time          string  `json:"time"`
	Amount        string  `json:"amount"`
	Status        string  `json:"status"`
	Id            int     `json:"id"`
	Service       string  `json:"service"`
	Token         *string `json:"token"`
	PurchaseToken *string `json:"purchase_token"`
}

// --- New Struct for FundingRequest ---
type FundingRequest struct {
	ID                int     `json:"id"`
	UserID            int     `json:"user_id"`
	ExternalReference string  `json:"external_reference"`
	AccountNumber     string  `json:"account_number"`
	Status            string  `json:"status"` // e.g., "pending", "completed", "failed"
	Amount            float64 `json:"amount"`
	CreatedAt         string  `json:"created_at"`         // Store as formatted string
	VirtualAccountID  string  `json:"virtual_account_id"` // New field to store SafeHaven's VA ID
}

// --- New Admin Struct ---
type Admin struct {
	ID               int        `json:"id"`
	Name             string     `json:"name"`
	Email            string     `json:"email"`
	Password         string     `json:"-"` // Exclude from JSON output
	Role             string     `json:"role"`
	VerifiedEmail    bool       `json:"verified_email"`
	OTP              *string    // Use pointer for nullable fields
	OTPExpires       *time.Time // Use pointer for nullable fields
	ResetToken       *string    // Use pointer for nullable fields
	ResetTokenExpiry *time.Time // Use pointer for nullable fields
}

func Conn() (*sql.DB, error) {

	// Get the environment (development, production, etc.)
	serverEnv := os.Getenv("GO_ENV")

	// Select DSN based on environment
	var dsn string
	if serverEnv == "development" {
		dsn = os.Getenv("TEST_POSTGRESS_URL")
	} else {
		dsn = os.Getenv("PROD_POSTGRESS_URL")
	}

	// Ensure DSN is not empty
	if dsn == "" {
		log.Fatalf("Database connection string (DSN) is not set for environment: %s", serverEnv)
	}

	// Open a connection to the database
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	// Set connection pool settings
	db.SetConnMaxLifetime(3 * time.Minute)
	db.SetMaxOpenConns(10) // Set to a suitable number for your app
	db.SetMaxIdleConns(5)

	// Ping the database to verify connection
	err = db.Ping()
	if err != nil {
		return nil, err
	}

	return db, nil
}

func GetTransactions(id string) ([]TransactionPayload, error) {
	db, err1 := Conn()
	if err1 != nil {
		return nil, err1
	}
	defer db.Close()

	// Use $1 for parameterized query and quote 'user' as it's a reserved keyword
	// Order by date and time in descending order to get the most recent transaction first
	rows, err := db.Query(`
    SELECT iconurl, title, date, time, amount, status, id, service, token, purchasetoken 
    FROM transactions 
    WHERE "user" = $1 OR receiver = $1 
    ORDER BY TO_DATE(date, 'DD Month, YYYY') DESC, time DESC
`, id)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Slice to hold the results
	var transactions []TransactionPayload

	// Iterate over the rows
	for rows.Next() {
		var transaction TransactionPayload
		err := rows.Scan(&transaction.IconUrl, &transaction.Title, &transaction.Date, &transaction.Time, &transaction.Amount, &transaction.Status, &transaction.Id, &transaction.Service, &transaction.Token, &transaction.PurchaseToken)
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, transaction)
	}

	// Check for errors from iterating over rows
	err = rows.Err()
	if err != nil {
		return nil, err
	}

	// Marshal the results into JSON
	return transactions, nil
}

func TransApprove(id string) ([]byte, error) {
	db, err1 := Conn()
	if err1 != nil {
		return nil, err1
	}
	defer db.Close()

	rows, err := db.Query("SELECT iconurl, title, date, time, amount, status FROM transactions WHERE \"user\" = $1 AND status = $2", id, "Approved")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []TransactionPayload

	for rows.Next() {
		var transaction TransactionPayload
		err := rows.Scan(&transaction.IconUrl, &transaction.Title, &transaction.Date, &transaction.Time, &transaction.Amount, &transaction.Status)
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, transaction)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	bs, _ := json.Marshal(transactions)
	return bs, nil
}

func GetWalletTransactions(id string) ([]byte, error) {
	db, err1 := Conn()
	if err1 != nil {
		return nil, err1
	}
	defer db.Close()

	rows, err := db.Query("SELECT iconurl, title, date, time, amount, status FROM wallets WHERE \"user\" = $1", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []TransactionPayload

	for rows.Next() {
		var transaction TransactionPayload
		err := rows.Scan(&transaction.IconUrl, &transaction.Title, &transaction.Date, &transaction.Time, &transaction.Amount, &transaction.Status)
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, transaction)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	bs, _ := json.Marshal(transactions)
	return bs, nil
}

func ConfirmBankDetialsExist(accountNumber, bankCode string, userId int) (*bool, error) {
	db, err := Conn()

	if err != nil {
		return nil, err
	}
	defer db.Close()

	query := "SELECT EXISTS(SELECT 1 FROM bank_details WHERE account_number = $1 AND bank_code = $2 AND user_id = $3)"
	var exists bool
	err = db.QueryRow(query, accountNumber, bankCode, userId).Scan(&exists)

	if err != nil {
		return nil, err
	}

	return &exists, nil

}

func CreateUserBankDetails(bankDetails *structs.UserBankDetails) error {
	db, err1 := Conn()
	if err1 != nil {
		return err1
	}
	defer db.Close()

	// Start a transaction to ensure both queries execute together
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	// Insert into bank_details table
	query := `INSERT INTO bank_details (bank_name, account_name, account_number, bank_code, recipient_id, user_id)
              VALUES ($1, $2, $3, $4, $5, $6)`
	_, err = tx.Exec(query, bankDetails.BankName, bankDetails.AccountName, bankDetails.AccountNumber, bankDetails.BankCode, bankDetails.RecipientId, bankDetails.UserId)
	if err != nil {
		tx.Rollback() // Rollback the transaction on failure
		return err
	}

	// Update the bank_set field in the users table
	updateQuery := `UPDATE users SET bank_set = true WHERE id = $1`
	_, err = tx.Exec(updateQuery, bankDetails.UserId)
	if err != nil {
		tx.Rollback() // Rollback the transaction on failure
		return err
	}

	// Commit the transaction
	err = tx.Commit()
	if err != nil {
		return err
	}

	return nil
}

func GetUserBankDetails(id int) (*[]structs.UserBankDetails, error) {

	db, err := Conn()

	if err != nil {
		return nil, err
	}

	defer db.Close()

	var bankDetailsList []structs.UserBankDetails

	query := "SELECT bank_name, account_name, account_number, bank_code, recipient_id, user_id FROM bank_details where user_id = $1"

	rows, err := db.Query(query, id)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var userBankDetails structs.UserBankDetails
		err := rows.Scan(
			&userBankDetails.BankName,
			&userBankDetails.AccountName,
			&userBankDetails.AccountNumber,
			&userBankDetails.BankCode,
			&userBankDetails.RecipientId,
			&userBankDetails.UserId,
		)

		if err != nil {
			return nil, err
		}

		bankDetailsList = append(bankDetailsList, userBankDetails)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	if len(bankDetailsList) == 0 {
		return nil, fmt.Errorf("no bank details found for user id %s", string(id))
	}

	return &bankDetailsList, nil

}

func SetTransaction(transaction *Transaction) error {
	db, err1 := Conn()
	if err1 != nil {
		return err1
	}
	defer db.Close()

	// Build dynamic query based on whether recipient is provided
	var query strings.Builder
	var values []interface{}
	var valueParams []string
	paramCount := 1

	// Base columns that are always included - note "user" is quoted
	columns := []string{"iconurl", "title", "date", "time", "amount", "status", "service", "token", `"user"`}
	values = []interface{}{
		transaction.IconUrl,
		transaction.Title,
		transaction.Date,
		transaction.Time,
		transaction.Amount,
		transaction.Status,
		transaction.Service,
		transaction.TransactionId,
		transaction.User,
	}

	// Add receiver if it's not empty
	if transaction.Recipient != "" {
		columns = append(columns, "receiver")
		values = append(values, transaction.Recipient)
	}

	if transaction.PurchaseToken != nil {
		columns = append(columns, "purchasetoken")
		values = append(values, *transaction.PurchaseToken)
	}

	// Generate the parameter placeholders ($1, $2, etc.)
	for range values {
		valueParams = append(valueParams, fmt.Sprintf("$%d", paramCount))
		paramCount++
	}

	// Construct the final query
	query.WriteString("INSERT INTO transactions (")
	query.WriteString(strings.Join(columns, ", "))
	query.WriteString(") VALUES (")
	query.WriteString(strings.Join(valueParams, ", "))
	query.WriteString(")")

	_, err := db.Exec(query.String(), values...)
	return err
}

func SetTransactionV2(transaction *Transaction) (*Transaction, error) {
	db, err1 := Conn()
	if err1 != nil {
		return nil, err1
	}
	defer db.Close()

	// Build dynamic query based on whether recipient is provided
	var query strings.Builder
	var values []interface{}
	var valueParams []string
	paramCount := 1

	// Base columns that are always included - note "user" is quoted
	columns := []string{"iconurl", "title", "date", "time", "amount", "status", "service", "token", `"user"`}
	values = []interface{}{
		transaction.IconUrl,
		transaction.Title,
		transaction.Date,
		transaction.Time,
		transaction.Amount,
		transaction.Status,
		transaction.Service,
		transaction.TransactionId,
		transaction.User,
	}

	// Add receiver if it's not empty
	if transaction.Recipient != "" {
		columns = append(columns, "receiver")
		values = append(values, transaction.Recipient)
	}

	if transaction.PurchaseToken != nil {
		columns = append(columns, "purchasetoken")
		values = append(values, *transaction.PurchaseToken)
	}

	// Generate the parameter placeholders ($1, $2, etc.)
	for range values {
		valueParams = append(valueParams, fmt.Sprintf("$%d", paramCount))
		paramCount++
	}

	// Construct the final query with RETURNING clause to get the inserted record
	query.WriteString("INSERT INTO transactions (")
	query.WriteString(strings.Join(columns, ", "))
	query.WriteString(") VALUES (")
	query.WriteString(strings.Join(valueParams, ", "))
	query.WriteString(") RETURNING id, iconurl, title, date, time, amount, status, service, token, \"user\", receiver, purchasetoken")

	// Execute query and scan the returned row
	var returnedTransaction Transaction
	var receiver sql.NullString
	var purchaseToken sql.NullString

	err := db.QueryRow(query.String(), values...).Scan(
		&returnedTransaction.ID,
		&returnedTransaction.IconUrl,
		&returnedTransaction.Title,
		&returnedTransaction.Date,
		&returnedTransaction.Time,
		&returnedTransaction.Amount,
		&returnedTransaction.Status,
		&returnedTransaction.Service,
		&returnedTransaction.TransactionId,
		&returnedTransaction.User,
		&receiver,
		&purchaseToken,
	)

	if err != nil {
		return nil, err
	}

	// Handle nullable fields
	if receiver.Valid {
		returnedTransaction.Recipient = receiver.String
	}
	if purchaseToken.Valid {
		returnedTransaction.PurchaseToken = &purchaseToken.String
	}

	return &returnedTransaction, nil
}

// GetTransactionByToken retrieves a transaction by its token
func GetTransactionByToken(token string) (*Transaction, error) {
	db, err := Conn()
	if err != nil {
		return nil, err
	}
	defer db.Close()

	var transaction Transaction
	query := `SELECT iconurl, title, date, time, amount, status, service, token, "user", receiver, purchasetoken 
              FROM transactions 
              WHERE token = $1`

	err = db.QueryRow(query, token).Scan(
		&transaction.IconUrl,
		&transaction.Title,
		&transaction.Date,
		&transaction.Time,
		&transaction.Amount,
		&transaction.Status,
		&transaction.Service,
		&transaction.TransactionId,
		&transaction.User,
		&transaction.Recipient,
		&transaction.PurchaseToken,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("transaction not found")
		}
		return nil, err
	}

	return &transaction, nil
}

func GetTransactionById(id int) (*Transaction, error) {
	db, err := Conn()
	if err != nil {
		return nil, err
	}
	defer db.Close()

	var transaction Transaction
	query := `SELECT iconurl, title, date, time, amount, status, service, token, "user", receiver, purchasetoken 
              FROM transactions 
              WHERE id = $1`

	err = db.QueryRow(query, id).Scan(
		&transaction.IconUrl,
		&transaction.Title,
		&transaction.Date,
		&transaction.Time,
		&transaction.Amount,
		&transaction.Status,
		&transaction.Service,
		&transaction.TransactionId,
		&transaction.User,
		&transaction.Recipient,
		&transaction.PurchaseToken,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("transaction not found")
		}
		return nil, err
	}

	return &transaction, nil
}

// UpdateTransactionStatus updates the status of a transaction by its token
func UpdateTransactionStatusToSuccess(token string) error {
	db, err := Conn()
	if err != nil {
		return err
	}
	defer db.Close()

	query := `UPDATE transactions 
              SET status = 'success' 
              WHERE token = $1`

	result, err := db.Exec(query, token)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("no transaction found with token: %s", token)
	}

	return nil
}

func UpdateTransactionStatus(token string, status string) error {
	db, err := Conn()
	if err != nil {
		return err
	}
	defer db.Close()

	query := `UPDATE transactions 
              SET status = $1 
              WHERE token = $2`

	result, err := db.Exec(query, status, token)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("no transaction found with token: %s", token)
	}

	return nil
}

// Convenience function that combines both operations
func GetAndUpdateTransactionToSuccess(token string) (*Transaction, error) {
	// First get the transaction
	transaction, err := GetTransactionByToken(token)
	if err != nil {
		return nil, fmt.Errorf("error getting transaction: %w", err)
	}

	// Then update its status
	err = UpdateTransactionStatusToSuccess(token)
	if err != nil {
		return nil, fmt.Errorf("error updating transaction status: %w", err)
	}

	// Update the status in our transaction object
	transaction.Status = "success"

	return transaction, nil
}

func SetWallets(transaction *Transaction) error {
	db, err1 := Conn()
	if err1 != nil {
		return err1
	}
	defer db.Close()

	query := `INSERT INTO wallets (iconurl, title, date, time, amount, status, "user")
              VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := db.Exec(query, transaction.IconUrl, transaction.Title, transaction.Date, transaction.Time, transaction.Amount, transaction.Status, transaction.User)

	return err
}

func GetUser() ([]User2, error) {
	db, err := Conn()
	if err != nil {
		return nil, err
	}
	defer db.Close()

	rows, err := db.Query("SELECT fullname, email, wallet FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User2

	for rows.Next() {
		var user User2
		err := rows.Scan(&user.Fullname, &user.Email, &user.Wallet)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return users, nil
}

func SetUser(user *structs.UserData) error {
	db, err1 := Conn()
	if err1 != nil {
		return err1
	}
	defer db.Close()

	query := `INSERT INTO users (email, fullname, phone, user_tag, password)
              VALUES ($1, $2, $3, $4, $5)`
	_, err := db.Exec(query, user.Email, user.Fullname, user.Phone, user.UserTag, user.Password)

	return err
}

func UpdateUserDeviceID(email string, deviceId string) error {
	db, err := Conn()
	if err != nil {
		return err
	}
	defer db.Close()

	query := `UPDATE users SET device_id = $1 WHERE email = $2`
	_, err = db.Exec(query, deviceId, email)

	return err
}

func CheckBalance(amount string, id int) (string, error) {
	db, err := Conn()
	if err != nil {
		return "", err
	}
	defer db.Close()

	amt, err := strconv.ParseFloat(amount, 64)
	if err != nil {
		return "", err
	}

	var wallet float64
	query := "SELECT wallet FROM users WHERE id = $1"
	err = db.QueryRow(query, id).Scan(&wallet)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", errors.New("no user found with the provided id")
		}
		return "", err
	}

	if amt > wallet {
		return "", errors.New("error")
	}

	return "okay", nil
}

// DeductUpfront attempts to deduct the amount from user's wallet and returns error if insufficient funds
func DeductUpfront(amount string, userId int) error {
	db, err := Conn()
	if err != nil {
		return fmt.Errorf("database connection failed: %v", err)
	}
	defer db.Close()

	// Start transaction
	tx, err := db.BeginTx(context.Background(), &sql.TxOptions{
		Isolation: sql.LevelSerializable,
	})
	if err != nil {
		return fmt.Errorf("failed to start transaction: %v", err)
	}
	defer tx.Rollback()

	// Deduct balance in single query
	result, err := tx.Exec(`
        UPDATE users 
        SET wallet = wallet - $1::numeric(15,2)
        WHERE id = $2 
            AND wallet >= $1::numeric(15,2)`,
		amount, userId,
	)
	if err != nil {
		return fmt.Errorf("deduction failed: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error checking affected rows: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("insufficient balance")
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %v", err)
	}

	return nil
}

// RefundBalance returns the deducted amount back to user's wallet
func RefundBalance(amount string, userId int) error {
	db, err := Conn()
	if err != nil {
		return fmt.Errorf("database connection failed: %v", err)
	}
	defer db.Close()

	// Start transaction
	tx, err := db.BeginTx(context.Background(), &sql.TxOptions{
		Isolation: sql.LevelSerializable,
	})
	if err != nil {
		return fmt.Errorf("failed to start transaction: %v", err)
	}
	defer tx.Rollback()

	// Add balance back in single query
	result, err := tx.Exec(`
        UPDATE users 
        SET wallet = wallet + $1::numeric(15,2)
        WHERE id = $2`,
		amount, userId,
	)
	if err != nil {
		return fmt.Errorf("refund failed: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error checking affected rows: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("user not found")
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %v", err)
	}

	return nil
}

func LoadWallet(email string) (float64, error) {
	db, err := Conn()
	if err != nil {
		return 0, err
	}
	defer db.Close()

	var wallet float64
	query := "SELECT wallet FROM users WHERE email = $1"
	err = db.QueryRow(query, email).Scan(&wallet)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, errors.New("no user found with the provided email")
		}
		return 0, err
	}

	return wallet, nil
}

// In your db package
func LockUser(userId int) error {
	db, err := Conn()
	if err != nil {
		log.Printf("Database connection failed: %v", err)
		return err
	}
	defer db.Close()

	// Test the connection with a simple query
	err = db.Ping()
	if err != nil {
		log.Printf("Database ping failed: %v", err)
		return err
	}
	log.Printf("Database connection successful for user lock operation (userId: %d)", userId)

	query := `UPDATE users SET locked = true WHERE id = $1 AND locked = false`
	result, err := db.Exec(query, userId)
	if err != nil {
		log.Printf("Lock query failed: %v", err)
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Printf("Error getting rows affected: %v", err)
		return err
	}

	if rowsAffected == 0 {
		log.Printf("No rows updated for userId %d - user might be already locked or doesn't exist", userId)
		return errors.New("user is already locked or doesn't exist")
	}

	log.Printf("Successfully locked user %d", userId)
	return nil
}
func UnlockUser(userId int) error {

	db, err := Conn()
	if err != nil {
		return err
	}
	defer db.Close()

	query := `UPDATE users SET locked = false WHERE id = $1`
	_, err = db.Exec(query, userId)
	return err
}

func UpdateBalance(email, amount string) error {
	log.Printf("Starting UpdateBalance for email: %s, amount to add: %s", email, amount)

	db, err := Conn()
	if err != nil {
		log.Printf("Database connection error: %v", err)
		return err
	}
	defer db.Close()

	// Parse amount as decimal to maintain precision
	amountToAdd, err := decimal.NewFromString(amount)
	if err != nil {
		log.Printf("Amount conversion error: %v", err)
		return err
	}

	// Start a transaction
	tx, err := db.Begin()
	if err != nil {
		log.Printf("Transaction start error: %v", err)
		return err
	}
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Recovered from panic: %v", r)
			tx.Rollback()
		}
	}()

	// Get current wallet balance with row lock
	var currentWalletStr string
	query := "SELECT wallet FROM users WHERE email = $1 FOR UPDATE"
	err = tx.QueryRow(query, email).Scan(&currentWalletStr)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Printf("No user found with email: %s", email)
			tx.Rollback()
			return errors.New("no user found with the provided email")
		}
		log.Printf("Error fetching wallet balance: %v", err)
		tx.Rollback()
		return err
	}

	currentWallet, err := decimal.NewFromString(currentWalletStr)
	if err != nil {
		log.Printf("Error parsing current wallet amount: %v", err)
		tx.Rollback()
		return err
	}
	log.Printf("Current wallet balance: %v", currentWallet)

	// Calculate new balance
	newBalance := currentWallet.Add(amountToAdd)
	log.Printf("Calculated new balance: %v = %v + %v", newBalance, currentWallet, amountToAdd)

	// Validate against numeric(15,2) constraints
	maxValue := decimal.NewFromFloat(9999999999999.99)
	if newBalance.GreaterThan(maxValue) {
		log.Printf("New balance %v would exceed maximum allowed value", newBalance)
		tx.Rollback()
		return errors.New("resulting balance would exceed maximum allowed value")
	}

	// Update wallet balance
	updateQuery := `UPDATE users SET wallet = $1 WHERE email = $2 RETURNING wallet`
	var updatedBalanceStr string
	err = tx.QueryRow(updateQuery, newBalance.String(), email).Scan(&updatedBalanceStr)
	if err != nil {
		log.Printf("Update error: %v", err)
		tx.Rollback()
		return err
	}

	updatedBalance, err := decimal.NewFromString(updatedBalanceStr)
	if err != nil {
		log.Printf("Error parsing updated balance: %v", err)
		tx.Rollback()
		return err
	}
	log.Printf("Updated wallet balance in database: %v", updatedBalance)

	// Verify the update
	if !updatedBalance.Equal(newBalance) {
		log.Printf("WARNING: Updated balance (%v) doesn't match calculated balance (%v)",
			updatedBalance, newBalance)
		tx.Rollback()
		return errors.New("balance update verification failed")
	}

	// Commit the transaction
	if err := tx.Commit(); err != nil {
		log.Printf("Commit error: %v", err)
		return err
	}

	log.Printf("Successfully increased wallet balance from %v to %v for email %s",
		currentWallet, updatedBalance, email)
	return nil
}

func TransferFunds(amount string, senderId, recipientId int) error {
	db, err := Conn()
	if err != nil {
		return fmt.Errorf("database connection failed: %v", err)
	}
	defer db.Close()

	// Start a transaction with serializable isolation level to prevent race conditions
	tx, err := db.BeginTx(context.Background(), &sql.TxOptions{
		Isolation: sql.LevelSerializable,
	})
	if err != nil {
		return fmt.Errorf("failed to start transaction: %v", err)
	}
	defer tx.Rollback() // Rollback if something goes wrong

	// Convert amount to float early to fail fast if invalid
	amountFloat, err := strconv.ParseFloat(amount, 64)
	if err != nil {
		return fmt.Errorf("invalid transfer amount format: %v", err)
	}

	if amountFloat <= 0 {
		return fmt.Errorf("transfer amount must be positive")
	}

	// Single query to verify both accounts exist, check balance, and perform the transfer
	result, err := tx.Exec(`
		WITH transfer AS (
			UPDATE users 
			SET wallet = wallet - $1::numeric(15,2)
			WHERE id = $2 
				AND EXISTS (SELECT 1 FROM users WHERE id = $3)  -- Verify recipient exists
				AND wallet >= $1::numeric(15,2)                 -- Check sufficient balance
			RETURNING id
		)
		UPDATE users 
		SET wallet = wallet + $1::numeric(15,2)
		WHERE id = $3 
			AND EXISTS (SELECT 1 FROM transfer)
	`, amount, senderId, recipientId)

	if err != nil {
		return fmt.Errorf("transfer failed: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error checking affected rows: %v", err)
	}

	if rowsAffected == 0 {
		// Determine the specific reason for failure
		var senderExists, recipientExists bool
		var senderBalance float64

		err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)", senderId).Scan(&senderExists)
		if err != nil {
			return fmt.Errorf("error verifying sender: %v", err)
		}

		err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)", recipientId).Scan(&recipientExists)
		if err != nil {
			return fmt.Errorf("error verifying recipient: %v", err)
		}

		if !senderExists {
			return fmt.Errorf("sender account not found")
		}
		if !recipientExists {
			return fmt.Errorf("recipient account not found")
		}

		// If both accounts exist, it must be insufficient funds
		err = tx.QueryRow("SELECT wallet FROM users WHERE id = $1", senderId).Scan(&senderBalance)
		if err != nil {
			return fmt.Errorf("error checking sender balance: %v", err)
		}

		return fmt.Errorf("insufficient balance: current balance %.2f, attempted transfer %s", senderBalance, amount)
	}

	// Commit the transaction
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %v", err)
	}

	return nil
}

func TransferFundsV2(amount string, senderId, recipientId int) error {
	db, err := Conn()
	if err != nil {
		return fmt.Errorf("database connection failed: %v", err)
	}
	defer db.Close()

	// Start a transaction with serializable isolation level to prevent race conditions
	tx, err := db.BeginTx(context.Background(), &sql.TxOptions{
		Isolation: sql.LevelSerializable,
	})
	if err != nil {
		return fmt.Errorf("failed to start transaction: %v", err)
	}
	defer tx.Rollback() // Rollback if something goes wrong

	// Convert amount to float early to fail fast if invalid
	amountFloat, err := strconv.ParseFloat(amount, 64)
	if err != nil {
		return fmt.Errorf("invalid transfer amount format: %v", err)
	}

	if amountFloat <= 0 {
		return fmt.Errorf("transfer amount must be positive")
	}

	// Query to get the sender's current balance with FOR UPDATE to lock the row
	var senderBalance string
	err = tx.QueryRow(`
		SELECT wallet 
		FROM users 
		WHERE id = $1 
		FOR UPDATE`,
		senderId,
	).Scan(&senderBalance)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("sender account not found")
		}
		return fmt.Errorf("failed to fetch sender balance: %v", err)
	}

	// Verify recipient exists and lock their row
	var recipientExists bool
	err = tx.QueryRow(`
		SELECT EXISTS(
			SELECT 1 
			FROM users 
			WHERE id = $1 
			FOR UPDATE
		)`,
		recipientId,
	).Scan(&recipientExists)
	if err != nil {
		return fmt.Errorf("failed to verify recipient: %v", err)
	}
	if !recipientExists {
		return fmt.Errorf("recipient account not found")
	}

	// Convert sender's balance to float for comparison
	senderBalanceFloat, err := strconv.ParseFloat(senderBalance, 64)
	if err != nil {
		return fmt.Errorf("invalid sender balance format in database: %v", err)
	}

	// Calculate new balance and check if it would be negative
	newBalance := senderBalanceFloat - amountFloat
	if newBalance < 0 {
		return fmt.Errorf("insufficient balance: transfer would result in negative balance")
	}

	// Format new balance to maintain consistent decimal places
	newBalanceStr := fmt.Sprintf("%.2f", newBalance)

	// Update sender's wallet with exact new balance
	result, err := tx.Exec(`
		UPDATE users 
		SET wallet = $1 
		WHERE id = $2`,
		newBalanceStr,
		senderId,
	)
	if err != nil {
		return fmt.Errorf("failed to update sender's balance: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil || rowsAffected != 1 {
		return fmt.Errorf("sender update failed: expected 1 row affected, got %d", rowsAffected)
	}

	// Update recipient's wallet
	result, err = tx.Exec(`
		UPDATE users 
		SET wallet = wallet + $1 
		WHERE id = $2`,
		amount,
		recipientId,
	)
	if err != nil {
		return fmt.Errorf("failed to update recipient's balance: %v", err)
	}

	rowsAffected, err = result.RowsAffected()
	if err != nil || rowsAffected != 1 {
		return fmt.Errorf("recipient update failed: expected 1 row affected, got %d", rowsAffected)
	}

	// Commit the transaction
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %v", err)
	}

	return nil
}
func UpdateWallet(id int, amount string) error {
	db, err1 := Conn()
	if err1 != nil {
		return err1
	}
	defer db.Close()

	amt, err := strconv.ParseFloat(amount, 64)
	if err != nil {
		return err
	}

	var wallet float64
	query := "SELECT wallet FROM users WHERE id = $1"
	err = db.QueryRow(query, id).Scan(&wallet)
	if err != nil {
		if err == sql.ErrNoRows {
			return errors.New("no user found with the provided id")
		}
		return err
	}

	new_balance := amt + wallet

	query1 := `UPDATE users SET wallet = $1 WHERE id = $2`
	_, err = db.Exec(query1, new_balance, id)

	return err
}

func IncreaseWallet(id int, amount string) error {
	log.Printf("Starting IncreaseWallet for user ID: %d, amount: %s", id, amount)

	db, err := Conn()
	if err != nil {
		log.Printf("Database connection error: %v", err)
		return err
	}
	defer db.Close()

	// Parse amount as decimal to maintain precision
	amt, err := decimal.NewFromString(amount)
	if err != nil {
		log.Printf("Amount conversion error: %v", err)
		return err
	}
	log.Printf("Converted amount: %v", amt)

	// Validate amount is positive
	if amt.LessThanOrEqual(decimal.Zero) {
		return errors.New("amount must be positive")
	}

	// Start a transaction
	tx, err := db.Begin()
	if err != nil {
		log.Printf("Transaction start error: %v", err)
		return err
	}
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Recovered from panic: %v", r)
			tx.Rollback()
		}
	}()

	// Get current wallet balance with row lock
	var currentWalletStr string
	query := "SELECT wallet FROM users WHERE id = $1 FOR UPDATE"
	err = tx.QueryRow(query, id).Scan(&currentWalletStr)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Printf("No user found with ID: %d", id)
			tx.Rollback()
			return errors.New("no user found with the provided id")
		}
		log.Printf("Error fetching wallet balance: %v", err)
		tx.Rollback()
		return err
	}

	currentWallet, err := decimal.NewFromString(currentWalletStr)
	if err != nil {
		log.Printf("Error parsing current wallet amount: %v", err)
		tx.Rollback()
		return err
	}
	log.Printf("Current wallet balance: %v", currentWallet)

	// Calculate new balance
	newBalance := currentWallet.Add(amt)
	log.Printf("Calculated new balance: %v = %v + %v", newBalance, currentWallet, amt)

	// Validate against numeric(15,2) constraints
	maxValue := decimal.NewFromFloat(9999999999999.99)
	if newBalance.GreaterThan(maxValue) {
		log.Printf("New balance %v would exceed maximum allowed value", newBalance)
		tx.Rollback()
		return errors.New("resulting balance would exceed maximum allowed value")
	}

	// Update wallet balance
	updateQuery := `UPDATE users SET wallet = $1 WHERE id = $2 RETURNING wallet`
	var updatedBalanceStr string
	err = tx.QueryRow(updateQuery, newBalance.String(), id).Scan(&updatedBalanceStr)
	if err != nil {
		log.Printf("Update error: %v", err)
		tx.Rollback()
		return err
	}

	updatedBalance, err := decimal.NewFromString(updatedBalanceStr)
	if err != nil {
		log.Printf("Error parsing updated balance: %v", err)
		tx.Rollback()
		return err
	}
	log.Printf("Updated wallet balance in database: %v", updatedBalance)

	// Verify the update
	if !updatedBalance.Equal(newBalance) {
		log.Printf("WARNING: Updated balance (%v) doesn't match calculated balance (%v)",
			updatedBalance, newBalance)
		tx.Rollback()
		return errors.New("balance update verification failed")
	}

	// Commit the transaction
	if err := tx.Commit(); err != nil {
		log.Printf("Commit error: %v", err)
		return err
	}

	log.Printf("Successfully increased wallet balance from %v to %v for user %d",
		currentWallet, updatedBalance, id)
	return nil
}

func WalletTrans(amount string, id int) (string, error) {
	db, err := Conn()
	if err != nil {
		return "", err
	}
	defer db.Close()

	amt, err := strconv.ParseFloat(amount, 64)
	if err != nil {
		return "", err
	}

	var wallet float64
	query := "SELECT wallet FROM users WHERE id = $1"
	err = db.QueryRow(query, id).Scan(&wallet)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", errors.New("no user found with the provided id")
		}
		return "", err
	}
	new_bal := wallet - amt
	query1 := `UPDATE users SET wallet = $1 WHERE id = $2`

	_, err = db.Exec(query1, new_bal, id)
	if err != nil {
		return "", err
	}

	return "okay", nil
}

func EmailExists(email string) (bool, error) {
	db, err := Conn()
	if err != nil {
		return false, err
	}
	defer db.Close()

	const query = "SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)"
	var exists bool
	err = db.QueryRow(query, email).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func StoreOTP(email string, otp string) error {
	db, err := Conn()
	if err != nil {
		return err
	}
	defer db.Close()

	// Store the OTP in the database with a timestamp
	expires := time.Now().Add(10 * time.Minute)
	_, err = db.Exec("INSERT INTO otp (email, pin, expires) VALUES ($1, $2, $3)", email, otp, expires)
	return err
}

func GetOTP(email string) (string, error) {
	db, err := Conn()
	if err != nil {
		return "", err
	}
	defer db.Close()

	var otp string
	var expires time.Time
	// First, get the OTP and expiration time
	err = db.QueryRow("SELECT pin, expires FROM otp WHERE email = $1", email).Scan(&otp, &expires)
	if err != nil {
		// If no OTP found, return the error
		return "", err
	}

	// Check if the OTP has expired
	if time.Now().After(expires) {
		return "", fmt.Errorf("OTP has expired")
	}

	// Update the verified_email field for the user
	_, err = db.Exec("UPDATE users SET verified_email = TRUE WHERE email = $1", email)
	if err != nil {
		return "", fmt.Errorf("failed to update verified_email: %v", err)
	}

	return otp, nil
}

func LoginUser(email, password string) (bool, error) {
	db, err := Conn()
	if err != nil {
		return false, err
	}
	defer db.Close()

	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM users WHERE email = $1 AND password = $2)"
	err = db.QueryRow(query, email, password).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

func GetUserbyEmail(email string) (User2, error) {
	db, err := Conn()
	if err != nil {
		return User2{}, err
	}
	defer db.Close()

	var user User2
	// Add `id` and `password` to the SELECT query
	var deviceID sql.NullString

	query := "SELECT id, fullname, phone, wallet, email, verified_email, password, user_tag, pin_set, bank_set, device_id FROM users WHERE email = $1"
	err = db.QueryRow(query, email).Scan(
		&user.ID,
		&user.Fullname,
		&user.Phone,
		&user.Wallet,
		&user.Email,
		&user.Verified,
		&user.Password,
		&user.UserTag,
		&user.PinSet,
		&user.BankSet,
		&deviceID, // Use sql.NullString instead of directly scanning into user.DeviceId
	)

	// After scanning, check if the device_id was valid/non-null
	if deviceID.Valid {
		// Only set the DeviceId field if it was not NULL in the database
		user.DeviceId = &deviceID.String // Assuming user.DeviceId is a *string
	} else {
		// If it was NULL, set to nil
		user.DeviceId = nil
	}

	if err != nil {
		if err == sql.ErrNoRows {
			return User2{}, err
		}
		return User2{}, err
	}

	return user, nil
}

func GetUserbyId(id int) (User2, error) {
	db, err := Conn()
	if err != nil {
		return User2{}, err
	}
	defer db.Close()

	var user User2
	var transactionPin *string
	var userTag *string
	var deviceID sql.NullString

	// Add `device_id` to the SELECT query
	query := "SELECT id, fullname, phone, wallet, email, verified_email, password, transaction_pin, pin_set, user_tag, device_id FROM users WHERE id = $1"
	err = db.QueryRow(query, id).Scan(
		&user.ID,
		&user.Fullname,
		&user.Phone,
		&user.Wallet,
		&user.Email,
		&user.Verified,
		&user.Password,
		&transactionPin, // Use the pointer here
		&user.PinSet,
		&userTag,  // Use the pointer here
		&deviceID, // Use the pointer here for potentially null device_id
	)

	if deviceID.Valid {
		// Only set the DeviceId field if it was not NULL in the database
		user.DeviceId = &deviceID.String // Assuming user.DeviceId is a *string
	} else {
		// If it was NULL, set to nil
		user.DeviceId = nil
	}

	// Check if there was an error scanning, other than no rows found
	if err != nil {
		if err == sql.ErrNoRows {
			return User2{}, fmt.Errorf("user not found")
		}
		return User2{}, err
	}

	// If transactionPin is not null, assign it to user
	if transactionPin != nil {
		user.TransactionPin = *transactionPin
	}

	// If user tag is not null, assign it to user
	if userTag != nil {
		user.UserTag = *userTag
	}

	return user, nil
}

func UpdateTransactionPin(id int, newPin string) error {
	db, err := Conn()
	if err != nil {
		return err
	}
	defer db.Close()

	// Prepare the update query to update transaction_pin and set pin_set to true
	query := "UPDATE users SET transaction_pin = $1, pin_set = $2 WHERE id = $3"
	result, err := db.Exec(query, newPin, true, id)
	if err != nil {
		return err
	}

	// Check if any rows were affected
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("no user found with the given id")
	}

	return nil
}

func GetTransactionPin(userID int) (string, error) {
	db, err := Conn()
	if err != nil {
		return "", err
	}
	defer db.Close()

	var transactionPin string
	// Fetch the transaction pin for the user
	query := "SELECT transaction_pin FROM users WHERE id = $1"
	err = db.QueryRow(query, userID).Scan(&transactionPin)
	if err != nil {
		return "", err
	}
	return transactionPin, nil
}

func StoreResetToken(email string, token string) error {
	db, err := Conn()
	if err != nil {
		return err
	}
	defer db.Close()

	expiration := time.Now().Add(20 * time.Minute)
	query := `UPDATE users SET reset_token = $1, reset_token_expiry = $2 WHERE email = $3`
	_, err = db.Exec(query, token, expiration, email)
	return err
}

func ValidateResetToken(token string) (string, error) {
	db, err := Conn()
	if err != nil {
		return "", err
	}
	defer db.Close()

	var email string
	var expiry time.Time
	query := `SELECT email, reset_token_expiry FROM users WHERE reset_token = $1`
	err = db.QueryRow(query, token).Scan(&email, &expiry)
	if err != nil {
		return "", fmt.Errorf("invalid token")
	}

	// Check if the token has expired
	if time.Now().After(expiry) {
		return "", fmt.Errorf("token expired")
	}

	return email, nil
}

func ResetPassword(email string, token string, newPassword string) error {
	db, err := Conn()
	if err != nil {
		return err
	}
	defer db.Close()

	// First verify that a user exists with matching email and token and token hasn't expired
	var exists bool
	verifyQuery := `
		SELECT EXISTS (
			SELECT 1 FROM users 
			WHERE email = $1 
			AND reset_token = $2 
			AND reset_token_expiry > CURRENT_TIMESTAMP
		)`
	err = db.QueryRow(verifyQuery, email, token).Scan(&exists)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("invalid or expired reset token")
	}

	// Update the password and clear the reset token
	updateQuery := `
		UPDATE users 
		SET password = $1, 
		    reset_token = NULL, 
		    reset_token_expiry = NULL 
		WHERE email = $2 
		AND reset_token = $3`
	result, err := db.Exec(updateQuery, newPassword, email, token)
	if err != nil {
		return err
	}

	// Double check that the update affected a row
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("password reset failed")
	}

	return nil
}
func DeleteUser(email string) (string, error) {
	db, err := Conn()
	if err != nil {
		return "", fmt.Errorf("could not connect to database: %v", err)
	}
	defer db.Close()

	// Start a new transaction
	tx, err := db.Begin()
	if err != nil {
		return "", fmt.Errorf("could not begin transaction: %v", err)
	}

	// Defer a rollback in case of error
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// Delete transactions linked to the email
	deleteTransactionsQuery := `DELETE FROM transactions WHERE "user" = $1`
	_, err = tx.Exec(deleteTransactionsQuery, email)
	if err != nil {
		return "", fmt.Errorf("could not delete transactions: %v", err)
	}

	// Delete user from the users table
	deleteUserQuery := `DELETE FROM users WHERE email = $1`
	_, err = tx.Exec(deleteUserQuery, email)
	if err != nil {
		return "", fmt.Errorf("could not delete user: %v", err)
	}

	// Commit the transaction if both deletions succeed
	if err = tx.Commit(); err != nil {
		return "", fmt.Errorf("could not commit transaction: %v", err)
	}

	return "ok", nil
}

func GetUserDetailsByTag(tag string) (User, error) {
	db, err := Conn()
	if err != nil {
		return User{}, err
	}
	defer db.Close()

	var user User
	query := "SELECT id, fullname, email FROM users WHERE user_tag = $1"
	err = db.QueryRow(query, tag).Scan(&user.ID, &user.FName, &user.Email)

	if err != nil {
		if err == sql.ErrNoRows {
			return User{}, fmt.Errorf("User not found")
		}
		return User{}, err
	}

	return user, nil
}

// --- New FundingRequest DB Functions ---

// CreateFundingRequest saves a new funding request in the database.
func CreateFundingRequest(req *FundingRequest) error {
	db, err := Conn()
	if err != nil {
		return fmt.Errorf("database connection failed: %v", err)
	}
	defer db.Close()

	query := `
		INSERT INTO funding_requests (user_id, external_reference, account_number, status, amount, created_at, virtual_account_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err = db.Exec(query, req.UserID, req.ExternalReference, req.AccountNumber, req.Status, req.Amount, req.CreatedAt, req.VirtualAccountID)
	if err != nil {
		return fmt.Errorf("failed to create funding request: %v", err)
	}
	return nil
}

// GetFundingRequestByExternalReference retrieves a funding request by its external reference.
func GetFundingRequestByExternalReference(externalRef string) (*FundingRequest, error) {
	db, err := Conn()
	if err != nil {
		return nil, fmt.Errorf("database connection failed: %v", err)
	}
	defer db.Close()

	var req FundingRequest
	query := `
		SELECT id, user_id, external_reference, account_number, status, amount, created_at, virtual_account_id
		FROM funding_requests
		WHERE external_reference = $1`
	err = db.QueryRow(query, externalRef).Scan(
		&req.ID, &req.UserID, &req.ExternalReference, &req.AccountNumber, &req.Status, &req.Amount, &req.CreatedAt, &req.VirtualAccountID,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("funding request with external reference %s not found", externalRef)
		}
		return nil, fmt.Errorf("failed to get funding request: %v", err)
	}
	return &req, nil
}

// UpdateFundingRequestStatus updates the status of a funding request.
func UpdateFundingRequestStatus(externalRef, status string) error {
	db, err := Conn()
	if err != nil {
		return fmt.Errorf("database connection failed: %v", err)
	}
	defer db.Close()

	query := `
		UPDATE funding_requests
		SET status = $1
		WHERE external_reference = $2`
	result, err := db.Exec(query, status, externalRef)
	if err != nil {
		return fmt.Errorf("failed to update funding request status: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error checking affected rows: %v", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("no funding request found with external reference %s to update", externalRef)
	}
	return nil
}

// DeleteFundingRequest deletes a funding request by its external reference.
func DeleteFundingRequest(externalRef string) error {
	db, err := Conn()
	if err != nil {
		return fmt.Errorf("database connection failed: %v", err)
	}
	defer db.Close()

	query := `
		DELETE FROM funding_requests
		WHERE external_reference = $1`
	result, err := db.Exec(query, externalRef)
	if err != nil {
		return fmt.Errorf("failed to delete funding request: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error checking affected rows: %v", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("no funding request found with external reference %s to delete", externalRef)
	}
	return nil
}

// GetUserFundingRequests retrieves all funding requests for a specific user ID.
func GetUserFundingRequests(userID int) ([]FundingRequest, error) {
	db, err := Conn()
	if err != nil {
		return nil, fmt.Errorf("database connection failed: %v", err)
	}
	defer db.Close()

	var requests []FundingRequest
	query := `
		SELECT id, user_id, external_reference, account_number, status, amount, created_at, virtual_account_id
		FROM funding_requests
		WHERE user_id = $1
		ORDER BY created_at DESC`
	rows, err := db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user funding requests: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var req FundingRequest
		if err := rows.Scan(&req.ID, &req.UserID, &req.ExternalReference, &req.AccountNumber, &req.Status, &req.Amount, &req.CreatedAt, &req.VirtualAccountID); err != nil {
			return nil, fmt.Errorf("failed to scan funding request row: %v", err)
		}
		requests = append(requests, req)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating funding request rows: %v", err)
	}
	return requests, nil
}

// --- Admin Functions ---

// GetUsersPaginated fetches users with pagination and optional filtering.
// Returns a slice of User2, total count, and an error.
func GetUsersPaginated(page, pageSize int, name, email, userID string) ([]User2, int, error) {
	db, err := Conn()
	if err != nil {
		return nil, 0, fmt.Errorf("database connection failed: %v", err)
	}
	defer db.Close()

	offset := (page - 1) * pageSize
	if offset < 0 { // Ensure offset is non-negative
		offset = 0
	}
	if pageSize <= 0 { // Ensure page size is positive
		pageSize = 10 // Default page size
	}

	var users []User2
	var totalCount int

	// Build the WHERE clause dynamically
	var conditions []string
	var args []interface{}
	paramCount := 1

	// Handle name and email with OR logic (since they're the same search term)
	if name != "" && email != "" {
		// Both name and email are the same search term, use OR
		conditions = append(conditions, fmt.Sprintf("(fullname ILIKE $%d OR email ILIKE $%d)", paramCount, paramCount))
		args = append(args, "%"+name+"%")
		paramCount++
	} else if name != "" {
		conditions = append(conditions, fmt.Sprintf("fullname ILIKE $%d", paramCount))
		args = append(args, "%"+name+"%")
		paramCount++
	} else if email != "" {
		conditions = append(conditions, fmt.Sprintf("email ILIKE $%d", paramCount))
		args = append(args, "%"+email+"%")
		paramCount++
	}

	// Handle userID separately with AND if other conditions exist
	if userID != "" {
		// For ID, checking partial match on string representation
		conditions = append(conditions, fmt.Sprintf("CAST(id AS TEXT) ILIKE $%d", paramCount))
		args = append(args, "%"+userID+"%")
		paramCount++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE " + strings.Join(conditions, " AND ")
	}

	// First, get the total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM users %s", whereClause)
	err = db.QueryRow(countQuery, args...).Scan(&totalCount)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get total user count: %v", err)
	}

	// Then, fetch the paginated data
	mainQuery := fmt.Sprintf(`
		SELECT id, fullname, phone, wallet, email, verified_email, password, transaction_pin, pin_set, user_tag, bank_set, locked, device_id
		FROM users %s
		ORDER BY id ASC
		LIMIT $%d OFFSET $%d`,
		whereClause, paramCount, paramCount+1)

	args = append(args, pageSize, offset)

	rows, err := db.Query(mainQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to fetch users: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var user User2
		var transactionPin sql.NullString
		var userTag sql.NullString
		var deviceID sql.NullString
		var wallet sql.NullFloat64 // Use NullFloat64 for wallet as it can be NULL in scan if value is 0.00?

		err := rows.Scan(
			&user.ID, &user.Fullname, &user.Phone, &wallet, &user.Email,
			&user.Verified, &user.Password, &transactionPin, &user.PinSet,
			&userTag, &user.BankSet, &user.Locked, &deviceID,
		)
		if err != nil {
			log.Printf("Error scanning user row: %v", err) // Log the specific error
			return nil, 0, fmt.Errorf("error scanning user row: %v", err)
		}

		if transactionPin.Valid {
			user.TransactionPin = transactionPin.String
		}
		if userTag.Valid {
			user.UserTag = userTag.String
		}
		if deviceID.Valid {
			user.DeviceId = &deviceID.String
		}
		if wallet.Valid {
			user.Wallet = wallet.Float64
		} else {
			user.Wallet = 0.0 // Default to 0 if wallet is NULL
		}

		users = append(users, user)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating user rows: %v", err)
	}

	return users, totalCount, nil
}

// GetAllTransactionsPaginated fetches all transactions with pagination and optional filtering.
func GetAllTransactionsPaginated(page, pageSize int, transactionType, status, userID string) ([]TransactionPayload, int, error) {
	db, err := Conn()
	if err != nil {
		return nil, 0, fmt.Errorf("database connection failed: %v", err)
	}
	defer db.Close()

	offset := (page - 1) * pageSize
	if offset < 0 {
		offset = 0
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	var transactions []TransactionPayload
	var totalCount int

	var conditions []string
	var args []interface{}
	paramCount := 1

	if transactionType != "" {
		conditions = append(conditions, fmt.Sprintf("service ILIKE $%d", paramCount))
		args = append(args, "%"+transactionType+"%")
		paramCount++
	}
	if status != "" {
		conditions = append(conditions, fmt.Sprintf("status ILIKE $%d", paramCount))
		args = append(args, "%"+status+"%")
		paramCount++
	}
	if userID != "" {
		// Assuming 'user' column stores the user ID as a string, or it needs casting
		conditions = append(conditions, fmt.Sprintf(`"user" ILIKE $%d`, paramCount)) // Quote "user" as it's a reserved keyword
		args = append(args, "%"+userID+"%")
		paramCount++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE " + strings.Join(conditions, " AND ")
	}

	// Get total count
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM transactions %s`, whereClause)
	err = db.QueryRow(countQuery, args...).Scan(&totalCount)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get total transaction count: %v", err)
	}

	// Fetch paginated transactions - NO RECIPIENT COLUMN SELECTED FOR TRANSACTIONPAYLOAD
	mainQuery := fmt.Sprintf(`
        SELECT iconurl, title, date, time, amount, status, id, service, token, purchasetoken
        FROM transactions %s
        ORDER BY TO_DATE(date, 'DD Month, キャップ') DESC, time DESC
        LIMIT $%d OFFSET $%d`,
		whereClause, paramCount, paramCount+1)

	args = append(args, pageSize, offset)

	rows, err := db.Query(mainQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to fetch transactions: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var transaction TransactionPayload
		var purchaseToken sql.NullString

		err := rows.Scan(
			&transaction.IconUrl, &transaction.Title, &transaction.Date, &transaction.Time,
			&transaction.Amount, &transaction.Status, &transaction.Id, &transaction.Service,
			&transaction.Token, &purchaseToken,
		)
		if err != nil {
			log.Printf("Error scanning transaction row (for TransactionPayload): %v", err)
			return nil, 0, fmt.Errorf("error scanning transaction row (for TransactionPayload): %v", err)
		}

		if purchaseToken.Valid {
			transaction.PurchaseToken = &purchaseToken.String
		}

		transactions = append(transactions, transaction)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating transaction rows: %v", err)
	}

	return transactions, totalCount, nil
}

// GetTransactionsForUserPaginated fetches transactions for a specific user with pagination.
// This replaces your original GetTransactions(id string) func.
func GetTransactionsForUserPaginated(userID string, page, pageSize int) ([]TransactionPayload, int, error) {
	db, err := Conn()
	if err != nil {
		return nil, 0, fmt.Errorf("database connection failed: %v", err)
	}
	defer db.Close()

	offset := (page - 1) * pageSize
	if offset < 0 {
		offset = 0
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	var transactions []TransactionPayload
	var totalCount int

	// First, get the total count for the user
	countQuery := `SELECT COUNT(*) FROM transactions WHERE "user" = $1 OR receiver = $1`
	err = db.QueryRow(countQuery, userID).Scan(&totalCount)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get total transaction count for user: %v", err)
	}

	// Then, fetch the paginated data for the user - NO RECIPIENT COLUMN SELECTED FOR TRANSACTIONPAYLOAD
	mainQuery := `
        SELECT iconurl, title, date, time, amount, status, id, service, token, purchasetoken
        FROM transactions
        WHERE "user" = $1 OR receiver = $1
        ORDER BY TO_DATE(date, 'DD Month, キャップ') DESC, time DESC
        LIMIT $2 OFFSET $3`

	rows, err := db.Query(mainQuery, userID, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to fetch transactions for user: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var transaction TransactionPayload
		var purchaseToken sql.NullString

		err := rows.Scan(
			&transaction.IconUrl, &transaction.Title, &transaction.Date, &transaction.Time, &transaction.Amount,
			&transaction.Status, &transaction.Id, &transaction.Service, &transaction.Token, &purchaseToken,
		)
		if err != nil {
			log.Printf("Error scanning user transaction row (for TransactionPayload): %v", err)
			return nil, 0, fmt.Errorf("error scanning user transaction row (for TransactionPayload): %v", err)
		}

		if purchaseToken.Valid {
			transaction.PurchaseToken = &purchaseToken.String
		}

		transactions = append(transactions, transaction)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating user transaction rows: %v", err)
	}

	return transactions, totalCount, nil
}

// GetAllFundingRequestsPaginated fetches all funding requests with pagination and optional filtering.
func GetAllFundingRequestsPaginated(page, pageSize int, status, userID string) ([]FundingRequest, int, error) {
	db, err := Conn()
	if err != nil {
		return nil, 0, fmt.Errorf("database connection failed: %v", err)
	}
	defer db.Close()

	offset := (page - 1) * pageSize
	if offset < 0 {
		offset = 0
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	var requests []FundingRequest
	var totalCount int

	var conditions []string
	var args []interface{}
	paramCount := 1

	if status != "" {
		conditions = append(conditions, fmt.Sprintf("status ILIKE $%d", paramCount))
		args = append(args, "%"+status+"%")
		paramCount++
	}
	if userID != "" {
		// Assuming user_id is an integer, so we parse it
		idInt, convErr := strconv.Atoi(userID)
		if convErr != nil {
			return nil, 0, fmt.Errorf("invalid user ID format: %v", convErr)
		}
		conditions = append(conditions, fmt.Sprintf("user_id = $%d", paramCount))
		args = append(args, idInt)
		paramCount++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE " + strings.Join(conditions, " AND ")
	}

	// Get total count
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM funding_requests %s`, whereClause)
	err = db.QueryRow(countQuery, args...).Scan(&totalCount)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get total funding request count: %v", err)
	}

	// Fetch paginated requests
	mainQuery := fmt.Sprintf(`
        SELECT id, user_id, external_reference, account_number, status, amount, created_at, virtual_account_id
        FROM funding_requests %s
        ORDER BY created_at DESC
        LIMIT $%d OFFSET $%d`,
		whereClause, paramCount, paramCount+1)

	args = append(args, pageSize, offset)

	rows, err := db.Query(mainQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to fetch funding requests: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var req FundingRequest
		err := rows.Scan(&req.ID, &req.UserID, &req.ExternalReference, &req.AccountNumber, &req.Status, &req.Amount, &req.CreatedAt, &req.VirtualAccountID)
		if err != nil {
			log.Printf("Error scanning funding request row: %v", err)
			return nil, 0, fmt.Errorf("error scanning funding request row: %v", err)
		}
		requests = append(requests, req)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating funding request rows: %v", err)
	}

	return requests, totalCount, nil
}

// // --- Admin Database Functions ---

// AdminExistsByEmail checks if an admin with the given email exists.
func AdminExistsByEmail(email string) (bool, error) {
	db, err := Conn()
	if err != nil {
		return false, err
	}
	defer db.Close()

	const query = "SELECT EXISTS(SELECT 1 FROM admins WHERE email = $1)"
	var exists bool
	err = db.QueryRow(query, email).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

// SetAdmin inserts a new admin into the database.
func SetAdmin(admin *Admin) error {
	db, err := Conn()
	if err != nil {
		return err
	}
	defer db.Close()

	query := `INSERT INTO admins (name, email, password, role) VALUES ($1, $2, $3, $4)`
	_, err = db.Exec(query, admin.Name, admin.Email, admin.Password, admin.Role)
	return err
}

// GetAdminByEmail retrieves an admin by their email.
func GetAdminByEmail(email string) (Admin, error) {
	db, err := Conn()
	if err != nil {
		return Admin{}, err
	}
	defer db.Close()

	var admin Admin
	var otp, resetToken sql.NullString
	var otpExpires, resetTokenExpiry sql.NullTime

	query := `
		SELECT id, name, email, password, role, verified_email, otp, otp_expires, reset_token, reset_token_expiry
		FROM admins WHERE email = $1`
	err = db.QueryRow(query, email).Scan(
		&admin.ID, &admin.Name, &admin.Email, &admin.Password, &admin.Role, &admin.VerifiedEmail,
		&otp, &otpExpires, &resetToken, &resetTokenExpiry,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return Admin{}, errors.New("admin not found")
		}
		return Admin{}, err
	}

	if otp.Valid {
		admin.OTP = &otp.String
	}
	if otpExpires.Valid {
		admin.OTPExpires = &otpExpires.Time
	}
	if resetToken.Valid {
		admin.ResetToken = &resetToken.String
	}
	if resetTokenExpiry.Valid {
		admin.ResetTokenExpiry = &resetTokenExpiry.Time
	}

	return admin, nil
}

func GetAdminById(id int) (Admin, error) {
	db, err := Conn()
	if err != nil {
		return Admin{}, err
	}
	defer db.Close()

	var admin Admin
	var otp, resetToken sql.NullString
	var otpExpires, resetTokenExpiry sql.NullTime

	query := `
		SELECT id, name, email, password, role, verified_email, otp, otp_expires, reset_token, reset_token_expiry
		FROM admins WHERE id = $1`
	err = db.QueryRow(query, id).Scan(
		&admin.ID, &admin.Name, &admin.Email, &admin.Password, &admin.Role, &admin.VerifiedEmail,
		&otp, &otpExpires, &resetToken, &resetTokenExpiry,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return Admin{}, errors.New("admin not found")
		}
		return Admin{}, err
	}

	if otp.Valid {
		admin.OTP = &otp.String
	}
	if otpExpires.Valid {
		admin.OTPExpires = &otpExpires.Time
	}
	if resetToken.Valid {
		admin.ResetToken = &resetToken.String
	}
	if resetTokenExpiry.Valid {
		admin.ResetTokenExpiry = &resetTokenExpiry.Time
	}

	return admin, nil
}

// StoreAdminOTP stores the OTP for an admin.
func StoreAdminOTP(email string, otp string) error {
	db, err := Conn()
	if err != nil {
		return err
	}
	defer db.Close()

	expires := time.Now().Add(10 * time.Minute)
	query := `UPDATE admins SET otp = $1, otp_expires = $2 WHERE email = $3`
	result, err := db.Exec(query, otp, expires, email)
	if err != nil {
		return err
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return errors.New("admin not found for OTP storage")
	}
	return nil
}

// GetAdminOTP retrieves and verifies the OTP for an admin.
func GetAdminOTP(email string) (string, error) {
	db, err := Conn()
	if err != nil {
		return "", err
	}
	defer db.Close()

	var otp sql.NullString
	var expires sql.NullTime

	err = db.QueryRow("SELECT otp, otp_expires FROM admins WHERE email = $1", email).Scan(&otp, &expires)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", errors.New("admin not found or no OTP set")
		}
		return "", err
	}
	if !otp.Valid || !expires.Valid {
		return "", errors.New("no active OTP found for this admin")
	}

	if time.Now().After(expires.Time) {
		return "", errors.New("OTP has expired")
	}

	// Mark email as verified if not already
	_, err = db.Exec("UPDATE admins SET verified_email = TRUE, otp = NULL, otp_expires = NULL WHERE email = $1", email)
	if err != nil {
		log.Printf("Failed to update admin verified_email or clear OTP: %v", err)
		// Don't return this error if OTP was valid; it's a secondary operation
	}

	return otp.String, nil
}

// StoreAdminResetToken stores a password reset token for an admin.
func StoreAdminResetToken(email string, token string) error {
	db, err := Conn()
	if err != nil {
		return err
	}
	defer db.Close()

	expiration := time.Now().Add(20 * time.Minute) // 20 minutes expiry
	query := `UPDATE admins SET reset_token = $1, reset_token_expiry = $2 WHERE email = $3`
	result, err := db.Exec(query, token, expiration, email)
	if err != nil {
		return err
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return errors.New("admin not found for reset token storage")
	}
	return nil
}

// ValidateAdminResetToken validates a password reset token for an admin.
func ValidateAdminResetToken(token string) (string, error) {
	db, err := Conn()
	if err != nil {
		return "", err
	}
	defer db.Close()

	var email string
	var expiry time.Time
	query := `SELECT email, reset_token_expiry FROM admins WHERE reset_token = $1`
	err = db.QueryRow(query, token).Scan(&email, &expiry)
	if err != nil {
		return "", errors.New("invalid or no reset token found")
	}

	if time.Now().After(expiry) {
		return "", errors.New("reset token has expired")
	}

	return email, nil
}

// ResetAdminPassword updates an admin's password and clears the reset token.
func ResetAdminPassword(email string, token string, newPasswordHash string) error {
	db, err := Conn()
	if err != nil {
		return err
	}
	defer db.Close()

	// Using a transaction to ensure atomicity
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() // Rollback on error

	// First verify that an admin exists with matching email and token and token hasn't expired
	var adminExists bool
	verifyQuery := `
        SELECT EXISTS (
            SELECT 1 FROM admins
            WHERE email = $1
            AND reset_token = $2
            AND reset_token_expiry > CURRENT_TIMESTAMP
        )`
	err = tx.QueryRow(verifyQuery, email, token).Scan(&adminExists)
	if err != nil {
		return err
	}
	if !adminExists {
		return errors.New("invalid or expired reset token for admin")
	}

	// Update the password and clear the reset token
	updateQuery := `
        UPDATE admins
        SET password = $1,
            reset_token = NULL,
            reset_token_expiry = NULL
        WHERE email = $2
        AND reset_token = $3` // Important: include token in WHERE for security
	result, err := tx.Exec(updateQuery, newPasswordHash, email, token)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return errors.New("admin password reset failed (no rows affected)")
	}

	return tx.Commit() // Commit the transaction
}
