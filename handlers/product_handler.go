package handlers

import (
	"io"
	"database/sql"
	"encoding/json"
	"go-ecommerce/db"
	"go-ecommerce/models"
	"go-ecommerce/utils"
	"net/http"
	"strconv"

)

func GetProducts(w http.ResponseWriter, r *http.Request) {
	rows, err := db.DB.Query("SELECT id, name, description, price FROM products")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		products = append(products, p)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}

func GetDetailProduct(w http.ResponseWriter, r *http.Request) {
	// Get id from query parameter: /products?id=1
	idStr := r.URL.Query().Get("id")

	// Validate the id
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid product id", http.StatusBadRequest)
		return
	}

	// Prepare query
	query := "SELECT id, name, description, price FROM products WHERE id = ?"
	row := db.DB.QueryRow(query, id)

	var p models.Product
	err = row.Scan(&p.ID, &p.Name, &p.Description, &p.Price)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Product not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Return JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}


func CreateProduct(w http.ResponseWriter, r *http.Request) {
	// Read body once
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}

	// Decode into map for validation
	var input map[string]interface{}
	if err := json.Unmarshal(body, &input); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Validate fields
	if errv := utils.CheckInput(input, models.Product{}); errv != nil {
		http.Error(w, errv.Error(), http.StatusBadRequest)
		return
	}

	// Decode into struct
	var p models.Product
	if err := json.Unmarshal(body, &p); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// ✅ Check if product with the same name already exists
	var existingID int
	err = db.DB.QueryRow("SELECT id FROM products WHERE name = ?", p.Name).Scan(&existingID)
	if err == nil {
		// Found an existing record
		http.Error(w, "Product with this name already exists", http.StatusConflict)
		return
	} else if err != sql.ErrNoRows {
		// Some DB error (not "not found")
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// ✅ Safe to insert new record
	query := "INSERT INTO products (name, description, price) VALUES (?, ?, ?)"
	result, err := db.DB.Exec(query, p.Name, p.Description, p.Price)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	p.ID = int(id)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}



func DeleteProduct(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	query := "DELETE FROM products WHERE id = ?"
	_, err = db.DB.Exec(query, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
