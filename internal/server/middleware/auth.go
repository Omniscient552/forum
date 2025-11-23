package middleware

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"time"

	"forum/internal/models"
	"forum/internal/server/handlers"
)

// Нужен для защиты, чтобы только авторизованные пользователи могли создавать посты
func AuthMiddleware(db *sql.DB, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Println("Checking the session")
		// Получаем куки с токеном сессии
		cookie, err := r.Cookie("session_token")
		if err != nil || cookie.Value == "" {
			log.Printf("Error %v or no cookies", err) // Если нету куки или ошибка не равна nil
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// Проверяем токен в базе данных
		var session models.Session

		err = db.QueryRow(`SELECT user_id, expires_at FROM sessions WHERE token = ?`, cookie.Value).Scan(&session.UserID, &session.ExpiresAt)
		if err != nil { // Eсли сессия не найдена перенаправляем на страницу входа
			if err == sql.ErrNoRows {
				log.Printf("No session for token %s", cookie.Value)
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}
			log.Printf("Database error in AuthMiddleware: %v", err)
			handlers.RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
			return
		}

		if session.ExpiresAt.Before(time.Now()) { // Eсли сессия истекла перенаправляем на страницу входа
			_, err = db.Exec(`DELETE FROM sessions WHERE token = ?`, cookie.Value)
			if err != nil {
				log.Printf("Database error in AuthMiddleware: %v", err)
				handlers.RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
				return
			}
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		k := models.ContextKey("user_id")
		// Сохраняем user_id в контексте запроса для использования в обработчиках
		ctx := context.WithValue(r.Context(), k, session.UserID)
		next(w, r.WithContext(ctx))
	}
}
