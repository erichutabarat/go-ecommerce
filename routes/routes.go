package routes

import (
	"go-ecommerce/handlers"
	"go-ecommerce/middlewares"
	"net/http"
)

func ProductRoutes(){
	http.HandleFunc("/products", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method{
		case http.MethodGet:
			id := r.URL.Query().Get("id")
			if id != "" {
				// if there’s ?id=1 → get detail
				handlers.GetDetailProduct(w, r)
			} else {
				// otherwise → get all
				handlers.GetProducts(w, r)
			}
		case http.MethodPost:
			middlewares.AdminAuth(handlers.CreateProduct)(w, r)
		case http.MethodDelete:
			middlewares.AdminAuth(handlers.DeleteProduct)(w, r)
		default:
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/admin", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method{
		case http.MethodPost:
			handlers.LoginAdmin(w, r)
		case http.MethodPut:
			handlers.RegisterAdmin(w, r)
		default:
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		}
	})
}