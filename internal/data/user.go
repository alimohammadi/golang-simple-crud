package data

import (
	"context"
	"database/sql"
	"time"

	"github.com/wingo-bingo/streaming/internal/models"
)

type UserModel struct {
	DB *sql.DB
}

// Insert a new user
func (m UserModel) Insert(user *models.User) error {
	query := `
        INSERT INTO users (username, phoneNumber, email, password)
        VALUES ($1, $2, $3, $4)
        RETURNING id, createdAt
    `
	// Ensure all fields are included in the arguments list in the correct order
	args := []interface{}{
		user.Username,
		user.PhoneNumber, // Assuming DB column name is 'phonenumber' (all lowercase)
		user.Email,
		user.Password, // This must be the HASHED password
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()

	// QueryRowContext executes the query and scans the returned values into the user struct
	err := m.DB.QueryRowContext(ctx, query, args...).Scan(&user.ID, &user.CreatedAt)

	// Handle any errors during the query (e.g., uniqueness constraint violations)
	if err != nil {
		return err
	}

	return nil
}

// Get user by phone number
func (m UserModel) GetByPhoneNumber(phoneNumber string) (*models.User, error) {
	query := `
        SELECT id, createdAt, username, phoneNumber
        FROM users
        WHERE phoneNumber = $1
    `

	var user models.User

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()

	err := m.DB.QueryRowContext(ctx, query, phoneNumber).
		Scan(&user.ID, &user.CreatedAt, &user.Username, &user.PhoneNumber)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

// Get user by phone number
func (m UserModel) GetByEmail(email string) (*models.User, error) {
	query := `
        SELECT id, createdAt, username, email
        FROM users
        WHERE email = $1
    `

	var user models.User

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()

	err := m.DB.QueryRowContext(ctx, query, email).
		Scan(&user.ID, &user.CreatedAt, &user.Username, &user.Email)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (m UserModel) GetByUsername(username string) (*models.User, error) {
	query := `
        SELECT id, createdAt, username, email
        FROM users
        WHERE username = $1
    `

	var user models.User

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()

	err := m.DB.QueryRowContext(ctx, query, username).
		Scan(&user.ID, &user.CreatedAt, &user.Username, &user.Email)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (m UserModel) GetPassByUsername(username string) (*models.User, error) {
	query := `
        SELECT id, password
        FROM users
        WHERE username = $1
    `

	var user models.User

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()

	err := m.DB.QueryRowContext(ctx, query, username).
		Scan(&user.ID, &user.Password)

	if err != nil {
		return nil, err
	}

	return &user, nil
}
