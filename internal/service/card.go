package service

import (
	"bank-api/internal/repository"
	"bank-api/internal/utils"
	"fmt"
	"time"
)

func CreateCard(accountID int) error {

	cardNumber := utils.GenerateCardNumber()

	expiry := time.Now().AddDate(3, 0, 0).Format("01/06")

	cvv := "123"

	query := `
		INSERT INTO cards (
			account_id,
			encrypted_number,
			encrypted_expiry,
			cvv_hash,
			hmac
		)
		VALUES ($1,$2,$3,$4,$5)
	`

	_, err := repository.DB.Exec(
		query,
		accountID,
		cardNumber,
		expiry,
		cvv,
		"demo-hmac",
	)

	fmt.Println(cardNumber)

	return err
}