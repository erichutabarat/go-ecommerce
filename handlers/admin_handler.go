package handlers

import (
	"database/sql"
	"encoding/json"
	"go-ecommerce/db"
	"go-ecommerce/models"
	"net/http"
	"io"
	"github.com/golang-jwt/jwt/v5"
	"os"
	"time"
	"golang.org/x/crypto/bcrypt"
)

// Login Admin
func LoginAdmin(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}

	var admin models.Admin
	if err := json.Unmarshal(body, &admin); err != nil {
		http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	var storedHash string
	err = db.DB.QueryRow("SELECT id, username, password FROM admin WHERE username = ?", admin.Username).
		Scan(&admin.ID, &admin.Username, &storedHash)

	if err == sql.ErrNoRows {
		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
		return
	} else if err != nil {
		http.Error(w, "Database error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Compare password with hash
	if err := bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(admin.Password)); err != nil {
		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
		return
	}

	// ✅ Generate JWT
	secret := os.Getenv("JWT_SECRET")
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": admin.Username,
		"exp":      time.Now().Add(24 * time.Hour).Unix(), // expires in 1 day
	})
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		http.Error(w, "Failed to create token", http.StatusInternalServerError)
		return
	}

	response := models.AdminResponse{
		ID:       admin.ID,
		Username: admin.Username,
		Token: tokenString,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// Register Admin
func RegisterAdmin(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}

	var admin models.Admin
	if err := json.Unmarshal(body, &admin); err != nil {
		http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	// ✅ Check if username already exists
	checkQuery := "SELECT username FROM admin WHERE username = ?"
	err = db.DB.QueryRow(checkQuery, admin.Username).Scan(&admin.Username)
	if err == nil {
		// If err == nil → username found
		http.Error(w, "Username already exists", http.StatusConflict)
		return
	}
	if err != sql.ErrNoRows {
		// Unexpected DB error
		http.Error(w, "Failed to check username: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// ✅ Hash the password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(admin.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Failed to hash password", http.StatusInternalServerError)
		return
	}

	// ✅ Insert new admin
	_, err = db.DB.Exec("INSERT INTO admin (username, password) VALUES (?, ?)", admin.Username, hashedPassword)
	if err != nil {
		http.Error(w, "Failed to register admin: "+err.Error(), http.StatusInternalServerError)
		return
	}

	response := models.AdminResponse{
		Username: admin.Username,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}