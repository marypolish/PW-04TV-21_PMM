package main

import (
	"fmt"
	"log"
	"net/http"

	"pw-04tv-21-pmm/handlers"
)

func main() {
	storage := handlers.NewStorage()

	// Реєстрація API обробника
	http.HandleFunc("/api/", handlers.APIHandler(storage))

	// Коренева сторінка з інформацією
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{
  "name": "Energy System REST API",
  "version": "1.0",
  "endpoints": {
    "generators": "/api/generators",
    "networks": "/api/networks",
    "consumers": "/api/consumers",
    "sensors": "/api/sensors"
  },
  "methods": ["GET", "POST", "DELETE"],
  "docs": "/openapi.yaml"
}`)
	})

	// Віддача OpenAPI специфікації (Swagger UI: https://editor.swagger.io - імпортувати openapi.yaml)
	http.HandleFunc("/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "openapi.yaml")
	})

	addr := ":8080"
	fmt.Printf("API сервер запущено на http://localhost%s\n", addr)
	fmt.Println("Документація: http://localhost:8080/openapi.yaml")
	log.Fatal(http.ListenAndServe(addr, nil))
}
