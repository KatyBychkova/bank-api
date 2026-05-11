package service

import (
	"bank-api/internal/repository"
	"log"
	"time"
)

func StartScheduler() {

	go func() {

		for {

			ProcessCreditPayments()

			log.Println("scheduler executed")

			time.Sleep(12 * time.Hour)
		}
	}()
}

func ProcessCreditPayments() {

	rows, err := repository.DB.Query(`
		SELECT id, monthly_payment
		FROM credits
	`)

	if err != nil {
		log.Println(err)
		return
	}

	defer rows.Close()

	for rows.Next() {

		var creditID int
		var monthlyPayment float64

		err := rows.Scan(
			&creditID,
			&monthlyPayment,
		)

		if err != nil {
			continue
		}

		log.Println(
			"processing credit",
			creditID,
			monthlyPayment,
		)
	}
}