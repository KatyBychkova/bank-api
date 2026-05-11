package service

import (
	"bank-api/internal/repository"
)

func CreateAccount(userID string, currency string) error {

	query := `
		INSERT INTO accounts (user_id, balance, currency)
		VALUES ($1, 0, $2)
	`

	_, err := repository.DB.Exec(
		query,
		userID,
		currency,
	)

	return err
}

func Deposit(accountID int, amount float64) error {

	query := `
		UPDATE accounts
		SET balance = balance + $1
		WHERE id = $2
	`

	_, err := repository.DB.Exec(
		query,
		amount,
		accountID,
	)

	return err
}