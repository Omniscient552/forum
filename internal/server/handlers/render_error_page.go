package handlers

import (
	"log"
	"net/http"
)

type ErrorPageData struct {
	ErrorCode    int
	ErrorMessage string
}

// Рендерит страницу ошибок
func RenderErrorPage(w http.ResponseWriter, errorCode int, errorMessage string) {
	log.Printf("Rendering error page: %d - %s", errorCode, errorMessage) // Логирование

	errorData := ErrorPageData{
		ErrorCode:    errorCode,
		ErrorMessage: errorMessage,
	}

	w.WriteHeader(errorCode)
	err := tmpl.ExecuteTemplate(w, "error.html", errorData)
	if err != nil {
		log.Printf("Error rendering error.html template: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}
