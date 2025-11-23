package handlers

import (
	"log"
	"net/http"

	"forum/internal/models"
)

// Обработчик для выхода
func (h *Handler) LogoutPage(w http.ResponseWriter, r *http.Request) {
	log.Printf("Received request for logout page: %s", r.Method)

	if r.Method == http.MethodGet {
		r.ParseForm()
		userID, ok := r.Context().Value(models.ContextKey("user_id")).(int)
		if !ok {
			log.Println("User unauthorized")
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		h.deleteUserSession(w, userID) // Удаляю сессию и куки
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	log.Printf("Unsupported method %s for %s", r.Method, r.URL.Path)
	RenderErrorPage(w, http.StatusMethodNotAllowed, "Method not allowed")
}
