package handlers

import (
	"context"
	"crypto/rand"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt"
	app "github.com/wingo-bingo/streaming/internal/app"
	"github.com/wingo-bingo/streaming/internal/models"
	"golang.org/x/crypto/bcrypt"
)

var jwtKey = []byte("secret_key")

type AuthHandler struct {
	App *app.Application
}

type Claims struct {
	Username string `json:"username"`
	jwt.StandardClaims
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

func (a *AuthHandler) LoginUser(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	err := a.App.ReadJSON(w, r, &input)
	if err != nil {
		a.App.ErrorResponse(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if input.Username == "" || input.Password == "" {
		a.App.ErrorResponse(w, http.StatusBadRequest, "username and password are required")
		return
	}

	/* ---------------- Get User Data From Database ---------------- */
	userData, err := a.App.Models.User.GetPassByUsername(input.Username)
	if err != nil {
		a.App.ErrorResponse(w, http.StatusBadGateway, "error occured")
		return
	}

	/* ---------------- Validate Password ---------------- */
	err = bcrypt.CompareHashAndPassword([]byte(userData.Password), []byte(input.Password))
	if err != nil {
		a.App.ErrorResponse(w, http.StatusInternalServerError, "Failed to process password")
		return
	}

	expirationTime := time.Now().Add(time.Minute * 5)
	claims := &Claims{
		Username: input.Username,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: expirationTime.Unix(),
		},
	}

	// Generate JWT Token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtKey)
	if err != nil {
		a.App.ErrorResponse(w, http.StatusInternalServerError, "Failed to generate token")
		return
	}

	// Save token in cookie
	http.SetCookie(w, &http.Cookie{
		Name:    "token",
		Value:   tokenString,
		Expires: expirationTime,
	})

	fmt.Println("token", userData, tokenString)
}
