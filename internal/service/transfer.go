package service

import (
	"bank-api/internal/repository"
	"errors"
)

func TransferMoney(from int, to int, amount float64) error {

	tx, err := repository.DB.Begin()
	if err != nil {
		return err
	}

	defer tx.Rollback()

	var balance float64

	err = tx.QueryRow(
		"SELECT balance FROM accounts WHERE id=$1",
		from,
	).Scan(&balance)

	if err != nil {
		return err
	}

	if balance < amount {
		return errors.New("insufficient funds")
	}

	_, err = tx.Exec(
		"UPDATE accounts SET balance = balance - $1 WHERE id=$2",
		amount,
		from,
	)

	if err != nil {
		return err
	}

	_, err = tx.Exec(
		"UPDATE accounts SET balance = balance + $1 WHERE id=$2",
		amount,
		to,
	)

	if err != nil {
		return err
	}

	_, err = tx.Exec(
		`INSERT INTO transactions(from_account,to_account,amount,type)
		 VALUES($1,$2,$3,$4)`,
		from,
		to,
		amount,
		"transfer",
	)

	if err != nil {
		return err
	}

	return tx.Commit()
}