package handlers

import (
	"bank-api/internal/models"
	"bank-api/internal/service"
	"encoding/json"
	"net/http"
)

func CreateCard(w http.ResponseWriter, r *http.Request) {

	var req models.CreateCardRequest

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	err = service.CreateCard(req.AccountID)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "card created",
	})
}

func GetCBRRate(w http.ResponseWriter, r *http.Request) {

	rate, err := service.GetCentralBankRate()

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"key_rate": rate,
	})
}

func SendTestEmail(w http.ResponseWriter, r *http.Request) {

	err := service.SendEmail(
		"test@test.com",
		"Bank API",
		"<h1>Email works</h1>",
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "email sent",
	})
}

func CreateCredit(w http.ResponseWriter, r *http.Request) {

	userID := r.Context().Value("userID").(string)

	var req models.CreditRequest

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	err = service.CreateCredit(
		userID,
		req.Amount,
		req.Months,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "credit created",
	})
}

func HealthCheck(w http.ResponseWriter, r *http.Request) {

	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
	})
}