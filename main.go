package main

import (
	"fmt"
	"go-ecommerce/db"
	"go-ecommerce/routes"
	"net/http"
)

func main() {
	db.Connect()

	routes.ProductRoutes()

	fmt.Println("🚀 Server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
