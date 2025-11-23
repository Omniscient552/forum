package handlers

import (
	"database/sql"
	"log"
	"net/http"
	"strings"
	"time"

	"forum/internal/models"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// Обработчик для страницы входа
func (h *Handler) LoginPage(w http.ResponseWriter, r *http.Request) {
	log.Printf("Received request for login page: %s", r.Method) // Логирование
	// log.Printf("Received request for login page: %s from %s at %s", r.Method, r.RemoteAddr, time.Now().Format(time.RFC3339))
	templateName := "login.html"

	if r.Method == http.MethodGet {
		if ok := h.checkSession(r); !ok { // Проверка авторизации
			renderTemplate(w, templateName, nil)
			return
		}

		log.Println("Session still active, redirect to home page")
		http.Redirect(w, r, "/", http.StatusSeeOther) // Если сессия все ещё активна, то пользователя сразу перекидывает на главную страницу
		return
	} else if r.Method == http.MethodPost {
		var user models.User

		r.ParseForm()
		user.UserName = strings.TrimSpace(r.FormValue("username"))
		user.Password = strings.TrimSpace(r.FormValue("password"))

		if len(user.UserName) == 0 || len(user.Password) == 0 {
			log.Println("Login or password is empty")
			renderTemplate(w, templateName, map[string]string{"Error": "Login or password is empty"})
			return
		}

		// -----------------------Проверяем с базой данных---------------------------------|

		err := h.DB.QueryRow(`SELECT user_id, password_hash FROM users WHERE user_login = ?`, user.UserName).Scan(&user.ID, &user.PasswordHash)
		if err == sql.ErrNoRows {
			log.Printf("User with name %s not found", user.UserName)
			renderTemplate(w, templateName, map[string]string{"Error": "Invalid username or password"})
			return
		} else if err != nil {
			log.Printf("Database error for login: %v", err) // Логирование ошибки базы данных
			RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
			return
		}

		if !verifyPassword(user.PasswordHash, user.Password) {
			log.Printf("Invalid password for user %s", user.UserName)
			renderTemplate(w, templateName, map[string]string{"Error": "Invalid username or password"})
			return
		}

		// -----------------------------Cессия-----------------------------------------------|

		h.deleteUserSession(w, user.ID) // Удаляем старую сессию и куки

		h.createUserSession(w, user.ID) // Создаем сессию и куки

		// ----------------------------------------------------------------------------------|

		log.Printf("User %s successfully logged in", user.UserName)
		http.Redirect(w, r, "/", http.StatusSeeOther) // Перенаправление на главную страницу
		return
	}
	log.Printf("Unsupported method %s for %s", r.Method, r.URL.Path)
	RenderErrorPage(w, http.StatusMethodNotAllowed, "Method not allowed")
}

// -----------------------------------------------------------------------|

// verifyPassword проверяет, соответствует ли пароль сохраненному хэшу
func verifyPassword(hashed, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hashed), []byte(password)) == nil
}

// -----------------------------------------------------------------------|

// Создаем сессии и куки
func (h *Handler) createUserSession(w http.ResponseWriter, userID int) {
	log.Printf("Create session for user %d", userID)

	var session models.Session
	session.Token = uuid.New().String() // Создаем сессию и преващаем его в строку
	session.ExpiresAt = time.Now().Add(24 * time.Hour)

	_, err := h.DB.Exec(`INSERT INTO sessions (user_id, token, expires_at) VALUES (?, ?, ?)`, userID, session.Token, session.ExpiresAt)
	if err != nil {
		log.Printf("Database error for login for session: %v", err) // Логирование ошибки базы данных
		RenderErrorPage(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	// ----------------------------Устанавливаем куки-------------------------------------|

	http.SetCookie(w, &http.Cookie{
		Name:    "session_token",
		Value:   session.Token,
		Expires: session.ExpiresAt,
		Path:    "/",
	})
}
