package server

import (
	"database/sql"
	"log"
	"net/http"

	"forum/internal/server/routes"
)

// Настраивает маршруты и запускает сервер
func StartServer(port string, db *sql.DB) error {
	// Настраиваем маршруты
	mux := routes.SetupRoutes(db)

	log.Printf("Server listening port %s", port)
	err := http.ListenAndServe(port, mux)
	if err != nil {
		return err
	}
	return nil
}
