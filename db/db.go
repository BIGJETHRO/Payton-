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
