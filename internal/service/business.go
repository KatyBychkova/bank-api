package service

import "bank-api/internal/repository"

type Analytics struct {
	Income  float64 `json:"income"`
	Expense float64 `json:"expense"`
}

func GetAnalytics(accountID int) (Analytics, error) {

	var analytics Analytics

	err := repository.DB.QueryRow(`
		SELECT
			COALESCE(SUM(
				CASE
					WHEN to_account = $1 THEN amount
					ELSE 0
				END
			),0),

			COALESCE(SUM(
				CASE
					WHEN from_account = $1 THEN amount
					ELSE 0
				END
			),0)

		FROM transactions
	`,
		accountID,
	).Scan(
		&analytics.Income,
		&analytics.Expense,
	)

	return analytics, err
}

func CreateCredit(
	userID string,
	amount float64,
	months int,
) error {

	rate := 21.0

	monthlyRate := rate / 12 / 100

	monthlyPayment :=
		amount *
			(monthlyRate *
				pow(1+monthlyRate, months)) /
			(pow(1+monthlyRate, months) - 1)

	query := `
		INSERT INTO credits (
			user_id,
			amount,
			interest_rate,
			months,
			monthly_payment
		)
		VALUES ($1,$2,$3,$4,$5)
	`

	_, err := repository.DB.Exec(
		query,
		userID,
		amount,
		rate,
		months,
		monthlyPayment,
	)

	return err
}

func pow(a float64, b int) float64 {

	result := 1.0

	for i := 0; i < b; i++ {
		result *= a
	}

	return result
}