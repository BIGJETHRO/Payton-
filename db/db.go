package db

import (
	structs "app/struct"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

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
	Fullname string `json:"fullname"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	Wallet   string `json:"wallet"`
	Verified string `json:"verified"`
}

type Transaction struct {
	IconUrl string `json:"icon_url"`
	Title   string `json:"title"`
	Date    string `json:"date"`
	Time    string `json:"time"`
	Amount  string `json:"amount"`
	Status  string `json:"status"`
	User    string `json:"user"`
}

type TransactionPayload struct {
	IconUrl string `json:"icon_url"`
	Title   string `json:"title"`
	Date    string `json:"date"`
	Time    string `json:"time"`
	Amount  string `json:"amount"`
	Status  string `json:"status"`
}

func Conn() (*sql.DB, error) {
	// PostgreSQL connection string
	dsn := "postgres://payton:securepassword@localhost:5432/payton?sslmode=disable"

	// Open a connection to the database
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	db.SetConnMaxLifetime(time.Minute * 3)

	// Ping the database to verify connection
	err = db.Ping()
	if err != nil {
		return nil, err
	}
	return db, nil
}

func GetTransactions(id string) ([]byte, error) {
    db, err1 := Conn()
    if err1 != nil {
        return nil, err1
    }
    defer db.Close()

    // Use $1 for parameterized query and quote 'user' as it's a reserved keyword
    // Order by date and time in descending order to get the most recent transaction first
    rows, err := db.Query(`
        SELECT iconurl, title, date, time, amount, status 
        FROM transactions 
        WHERE "user" = $1 
        ORDER BY date DESC, time DESC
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
        err := rows.Scan(&transaction.IconUrl, &transaction.Title, &transaction.Date, &transaction.Time, &transaction.Amount, &transaction.Status)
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
    bs, _ := json.Marshal(transactions)
    return bs, nil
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

func SetTransaction(transaction *Transaction) error {
	db, err1 := Conn()
	if err1 != nil {
		return err1
	}
	defer db.Close()

	query := `INSERT INTO transactions (iconurl, title, date, time, amount, status, "user")
              VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := db.Exec(query, transaction.IconUrl, transaction.Title, transaction.Date, transaction.Time, transaction.Amount, transaction.Status, transaction.User)

	return err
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

	query := `INSERT INTO users (email, fullname, phone, password)
              VALUES ($1, $2, $3, $4)`
	_, err := db.Exec(query, user.Email, user.Fullname, user.Phone, user.Password)

	return err
}

func CheckBalance(amount, email string) (string, error) {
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
	query := "SELECT wallet FROM users WHERE email = $1"
	err = db.QueryRow(query, email).Scan(&wallet)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", errors.New("no user found with the provided email")
		}
		return "", err
	}

	if amt > wallet {
		return "", errors.New("error")
	}

	return "okay", nil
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

func UpdateBalance(email, amount string) error {
	db, err1 := Conn()
	if err1 != nil {
		return err1
	}
	defer db.Close()

	query := `UPDATE users SET wallet = $1 WHERE email = $2`
	_, err := db.Exec(query, amount, email)

	return err
}

func UpdateWallet(email, amount string) error {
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
	query := "SELECT wallet FROM users WHERE email = $1"
	err = db.QueryRow(query, email).Scan(&wallet)
	if err != nil {
		if err == sql.ErrNoRows {
			return errors.New("no user found with the provided email")
		}
		return err
	}

	new_balance := amt + wallet

	query1 := `UPDATE users SET wallet = $1 WHERE email = $2`
	_, err = db.Exec(query1, new_balance, email)

	return err
}

func WalletTrans(amount, email string) (string, error) {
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
	query := "SELECT wallet FROM users WHERE email = $1"
	err = db.QueryRow(query, email).Scan(&wallet)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", errors.New("no user found with the provided email")
		}
		return "", err
	}
	new_bal := wallet - amt
	query1 := `UPDATE users SET wallet = $1 WHERE email = $2`

	_, err = db.Exec(query1, new_bal, email)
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
	err = db.QueryRow("SELECT pin, expires FROM otp WHERE email = $1", email).Scan(&otp, &expires)
	if err != nil {
		return "", err
	}

	// Check if the OTP has expired
	if time.Now().After(expires) {
		return "", fmt.Errorf("OTP has expired")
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
	query := "SELECT fullname, phone, wallet, email, verified_email FROM users WHERE email = $1"
	err = db.QueryRow(query, email).Scan(&user.Fullname, &user.Phone, &user.Wallet, &user.Email, &user.Verified)

	if err != nil {
		if err == sql.ErrNoRows {
			return User2{}, err
		}
		return User2{}, err
	}

	return user, nil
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

func ResetPassword(token string, newPassword string) error {
	db, err := Conn()
	if err != nil {
		return err
	}
	defer db.Close()

	// Validate the token
	email, err := ValidateResetToken(token)
	if err != nil {
		return err
	}

	// Update the password in the database and clear the reset token
	query := `UPDATE users SET password = $1, reset_token = NULL, reset_token_expiry = NULL WHERE email = $2`
	_, err = db.Exec(query, newPassword, email)
	return err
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