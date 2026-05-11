package models

import "time"

type User struct {
	ID           int       `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Account struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Balance   float64   `json:"balance"`
	Currency  string    `json:"currency"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateAccountRequest struct {
	Currency string `json:"currency"`
}

type DepositRequest struct {
	AccountID int     `json:"account_id"`
	Amount    float64 `json:"amount"`
}

type TransferRequest struct {
	FromAccount int     `json:"from_account"`
	ToAccount   int     `json:"to_account"`
	Amount      float64 `json:"amount"`
}

type CreateCardRequest struct {
	AccountID int `json:"account_id"`
}

type CreditRequest struct {
	Amount float64 `json:"amount"`
	Months int     `json:"months"`
}