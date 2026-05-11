package handlers

import (
	"bank-api/internal/models"
	"bank-api/internal/service"
	"encoding/json"
	"net/http"
)

func Transfer(w http.ResponseWriter, r *http.Request) {

	var req models.TransferRequest

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	err = service.TransferMoney(
		req.FromAccount,
		req.ToAccount,
		req.Amount,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "transfer completed",
	})
}