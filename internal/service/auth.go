package service

import (
	"bank-api/internal/models"
	"bank-api/internal/repository"
	"bank-api/internal/utils"
	"database/sql"
	"errors"
	"strconv"
)

func RegisterUser(req models.RegisterRequest) error {

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return err
	}

	query := `
		INSERT INTO users (username, email, password_hash)
		VALUES ($1, $2, $3)
	`

	_, err = repository.DB.Exec(
		query,
		req.Username,
		req.Email,
		hashedPassword,
	)

	return err
}

func LoginUser(req models.LoginRequest) (string, error) {

	var user models.User

	query := `
		SELECT id, password_hash
		FROM users
		WHERE email = $1
	`

	err := repository.DB.QueryRow(
		query,
		req.Email,
	).Scan(
		&user.ID,
		&user.PasswordHash,
	)

	if err == sql.ErrNoRows {
		return "", errors.New("user not found")
	}

	if err != nil {
		return "", err
	}

	err = utils.CheckPassword(
		user.PasswordHash,
		req.Password,
	)

	if err != nil {
		return "", errors.New("invalid password")
	}

	token, err := utils.GenerateJWT(
		strconv.Itoa(user.ID),
	)

	if err != nil {
		return "", err
	}

	return token, nil
}