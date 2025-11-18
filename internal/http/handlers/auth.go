package handlers

import (
	"context"
	"crypto/rand"
	"fmt"
	"log"
	"net/http"
	"time"

	app "github.com/wingo-bingo/streaming/internal/app"
	"github.com/wingo-bingo/streaming/internal/models"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	App *app.Application
}

func NewAuthHandler(a *app.Application) *AuthHandler {
	return &AuthHandler{App: a}
}

/* ---------------- PASSWORD HASHING ---------------- */
func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

/* ---------------- OTP GENERATOR ---------------- */
func generateOTP() string {
	otp := make([]byte, 2)
	_, err := rand.Read(otp)
	if err != nil {
		log.Fatal("Error generating OTP:", err)
	}
	return fmt.Sprintf("%04d", int(otp[0])%10000)
}

/* ---------------- SIGNUP HANDLER ---------------- */
func (a *AuthHandler) SignupUserHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Username    string `json:"username"`
		Password    string `json:"password"`
		PhoneNumber string `json:"phoneNumber"`
		Email       string `json:"email"`
	}

	// Parse JSON
	err := a.App.ReadJSON(w, r, &input)
	if err != nil {
		a.App.ErrorResponse(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	// Validate required fields
	if input.Username == "" || input.Password == "" {
		a.App.ErrorResponse(w, http.StatusBadRequest, "username and password are required")
		return
	}
	if input.PhoneNumber == "" && input.Email == "" {
		a.App.ErrorResponse(w, http.StatusBadRequest, "phoneNumber or email is required")
		return
	}

	/* ---------------- CHECK USERNAME UNIQUE ---------------- */
	existingUser, _ := a.App.Models.User.GetByUsername(input.Username)
	if existingUser != nil {
		a.App.ErrorResponse(w, http.StatusConflict, "Username already taken")
		return
	}

	/* ---------------- CHECK PHONE UNIQUE ---------------- */
	if input.PhoneNumber != "" {
		user, _ := a.App.Models.User.GetByPhoneNumber(input.PhoneNumber)
		if user != nil {
			a.App.ErrorResponse(w, http.StatusConflict, "Phone number already registered")
			return
		}
	}

	/* ---------------- CHECK EMAIL UNIQUE ---------------- */
	if input.Email != "" {
		user, _ := a.App.Models.User.GetByEmail(input.Email)
		fmt.Print("email input", user)
		if user != nil {
			a.App.ErrorResponse(w, http.StatusConflict, "Email already registered")
			return
		}
	}

	/* ---------------- GENERATE OTP ---------------- */
	otp := generateOTP()

	/* ---------------- HASH PASSWORD ---------------- */
	hashedPassword, err := hashPassword(input.Password)
	if err != nil {
		a.App.ErrorResponse(w, http.StatusInternalServerError, "Failed to process password")
		return
	}

	/* ---------------- STORE TEMP USER DATA IN REDIS ---------------- */
	key := "otp:" + input.Username

	userData := map[string]interface{}{
		"username":    input.Username,
		"password":    hashedPassword,
		"phoneNumber": input.PhoneNumber,
		"email":       input.Email,
		"otp":         otp,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = a.App.Cache.HSet(ctx, key, userData).Err()
	if err != nil {
		a.App.ErrorResponse(w, http.StatusInternalServerError, "Failed to store signup data")
		return
	}

	a.App.Cache.Expire(ctx, key, 5*time.Minute)

	a.App.Logger.Println("Generated OTP:", otp)

	a.App.WriteJSON(w, http.StatusOK, app.Envelope{
		"success": true,
		"message": "OTP sent successfully",
	}, nil)
}

/* ---------------- VERIFY OTP + REGISTER ---------------- */
func (a *AuthHandler) VerifyAndRegisterUserHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Username string `json:"username"`
		OTP      string `json:"otp"`
	}

	err := a.App.ReadJSON(w, r, &input)
	if err != nil {
		a.App.ErrorResponse(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if input.Username == "" || input.OTP == "" {
		a.App.ErrorResponse(w, http.StatusBadRequest, "username and otp are required")
		return
	}

	/* ---------------- GET REDIS USER DATA ---------------- */
	key := "otp:" + input.Username

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	userData, err := a.App.Cache.HGetAll(ctx, key).Result()
	if err != nil || len(userData) == 0 {
		a.App.ErrorResponse(w, http.StatusUnauthorized, "Invalid or expired OTP")
		return
	}

	/* ---------------- VERIFY OTP ---------------- */
	if userData["otp"] != input.OTP {
		a.App.ErrorResponse(w, http.StatusUnauthorized, "Invalid OTP")
		return
	}

	/* ---------------- CREATE USER FROM REDIS DATA ---------------- */
	user := models.User{
		Username:    input.Username,
		Email:       userData["email"],
		PhoneNumber: userData["phoneNumber"],
		Password:    userData["password"], // already hashed
	}

	/* ---------------- INSERT USER INTO DB ---------------- */
	err = a.App.Models.User.Insert(&user)
	if err != nil {
		a.App.Logger.Println("Error registering user:", err)
		a.App.ErrorResponse(w, http.StatusInternalServerError, "Failed to register user")
		return
	}

	/* ---------------- DELETE OTP FROM REDIS ---------------- */
	a.App.Cache.Del(ctx, key)

	/* ---------------- SUCCESS ---------------- */
	a.App.WriteJSON(w, http.StatusOK, app.Envelope{
		"success": true,
		"message": "User registered successfully",
		"data":    user,
	}, nil)
}
