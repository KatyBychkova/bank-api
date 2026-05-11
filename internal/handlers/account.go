package handlers

import (
	"bank-api/internal/models"
	"bank-api/internal/service"
	"encoding/json"
	"net/http"
)

func GetAccounts(w http.ResponseWriter, r *http.Request) {

	userID := r.Context().Value("userID")

	response := map[string]interface{}{
		"message": "Protected route works",
		"user_id": userID,
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(response)
}

func CreateAccount(w http.ResponseWriter, r *http.Request) {

	userID := r.Context().Value("userID").(string)

	var req models.CreateAccountRequest

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	err = service.CreateAccount(
		userID,
		req.Currency,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Account created",
	})
}

func Deposit(w http.ResponseWriter, r *http.Request) {

	var req models.DepositRequest

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	err = service.Deposit(
		req.AccountID,
		req.Amount,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Balance updated",
	})
}

func Analytics(w http.ResponseWriter, r *http.Request) {

	accountID := 1

	analytics, err := service.GetAnalytics(accountID)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(analytics)
}